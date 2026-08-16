package application

import (
	"context"
	"strings"
	"time"

	"github.com/wyw14/cry017/internal/domain"
)

type OrganizationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewOrganizationService(repo Repository, clock Clock, ids IDGenerator) *OrganizationService {
	return &OrganizationService{repo: repo, clock: clock, ids: ids}
}

func (s *OrganizationService) Create(ctx context.Context, actorID, name string, meta RequestMeta) (domain.Organization, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Organization{}, domain.ErrInvalidTransition
	}
	now := s.clock.Now()
	ws := domain.Organization{ID: s.ids.New(), Name: strings.TrimSpace(name), OwnerID: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateOrganization(ctx, ws); err != nil {
		return domain.Organization{}, err
	}
	if err := s.repo.UpsertMembership(ctx, domain.Membership{OrganizationID: ws.ID, UserID: actorID, Role: domain.RoleOwner, Status: domain.MembershipActive, JoinedAt: now}); err != nil {
		return domain.Organization{}, err
	}
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: ws.ID, Action: "organization.create", TargetType: "organization", TargetID: ws.ID, RequestID: meta.RequestID, CreatedAt: now})
	return ws, nil
}

func (s *OrganizationService) Invite(ctx context.Context, actorID, organizationID, email string, role domain.OrganizationRole, meta RequestMeta) (domain.Invitation, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Invitation{}, err
	}
	member, memberErr := s.repo.Membership(ctx, organizationID, actorID)
	if memberErr != nil {
		member = domain.Membership{}
	}
	if !domain.CanManageOrganization(actor, &member) || role == domain.RoleOwner {
		return domain.Invitation{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	invite := domain.Invitation{ID: s.ids.New(), OrganizationID: organizationID, Email: strings.ToLower(strings.TrimSpace(email)), Role: role, InvitedBy: actorID, Status: domain.InvitationPending, ExpiresAt: now.Add(72 * time.Hour), CreatedAt: now}
	if err := s.repo.CreateInvitation(ctx, invite); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: organizationID, Action: "member.invite", TargetType: "invitation", TargetID: invite.ID, RequestID: meta.RequestID, CreatedAt: now}); err != nil {
		return domain.Invitation{}, err
	}
	return invite, nil
}

func (s *OrganizationService) AcceptInvitation(ctx context.Context, actorID, invitationID string) error {
	invite, err := s.repo.InvitationByID(ctx, invitationID)
	if err != nil {
		return err
	}
	user, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if invite.Status != domain.InvitationPending || !now.Before(invite.ExpiresAt) || !strings.EqualFold(invite.Email, user.Email) {
		return domain.ErrInvalidTransition
	}
	invite.Status = domain.InvitationAccepted
	if err := s.repo.UpdateInvitation(ctx, invite); err != nil {
		return err
	}
	return s.repo.UpsertMembership(ctx, domain.Membership{OrganizationID: invite.OrganizationID, UserID: actorID, Role: invite.Role, Status: domain.MembershipActive, JoinedAt: now})
}

func (s *OrganizationService) TransferOwnership(ctx context.Context, actorID, organizationID, targetID string, meta RequestMeta) error {
	owner, err := s.repo.Membership(ctx, organizationID, actorID)
	if err != nil {
		return err
	}
	target, err := s.repo.Membership(ctx, organizationID, targetID)
	if err != nil {
		return err
	}
	if err := domain.ValidateTransfer(owner, target); err != nil {
		return err
	}
	organization, err := s.repo.OrganizationByID(ctx, organizationID)
	if err != nil {
		return err
	}
	organization.OwnerID = targetID
	organization.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateOrganization(ctx, organization); err != nil {
		return err
	}
	owner.Role = domain.RoleAdmin
	if err := s.repo.UpsertMembership(ctx, owner); err != nil {
		return err
	}
	target.Role = domain.RoleOwner
	if err := s.repo.UpsertMembership(ctx, target); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: organizationID, Action: "ownership.transfer", TargetType: "user", TargetID: targetID, RequestID: meta.RequestID, CreatedAt: now})
}
