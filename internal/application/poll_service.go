package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry017/internal/domain"
)

type PollService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreatePollInput struct {
	OrganizationID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.PollVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewPollService(repo Repository, clock Clock, ids IDGenerator) *PollService {
	return &PollService{repo: repo, clock: clock, ids: ids}
}

func (s *PollService) Create(ctx context.Context, actorID, idempotencyKey string, in CreatePollInput, meta RequestMeta) (domain.Poll, error) {
	member, err := s.repo.Membership(ctx, in.OrganizationID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Poll{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Poll{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.OrganizationID, actorID, "poll.create", idempotencyKey)
	pollID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		poll := domain.Poll{ID: s.ids.New(), OrganizationID: in.OrganizationID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.PollDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreatePoll(ctx, poll); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), OrganizationID: in.OrganizationID, ActorID: actorID, PollID: poll.ID, Kind: "poll.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: in.OrganizationID, Action: "poll.create", TargetType: "poll", TargetID: poll.ID, RequestID: meta.RequestID, CreatedAt: now})
		return poll.ID, nil
	})
	if err != nil {
		return domain.Poll{}, err
	}
	return s.repo.PollByID(ctx, pollID)
}

func (s *PollService) Transition(ctx context.Context, actorID, pollID string, to domain.PollStatus, meta RequestMeta) (domain.Poll, error) {
	poll, err := s.repo.PollByID(ctx, pollID)
	if err != nil {
		return domain.Poll{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Poll{}, err
	}
	member, _ := s.repo.Membership(ctx, poll.OrganizationID, actorID)
	if !domain.CanEditPoll(actor, poll, &member) || !poll.CanTransition(to) {
		return domain.Poll{}, domain.ErrForbidden
	}
	poll.Status = to
	poll.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdatePoll(ctx, poll); err != nil {
		return domain.Poll{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), OrganizationID: poll.OrganizationID, ActorID: actorID, PollID: poll.ID, Kind: "poll." + string(to), CreatedAt: poll.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: poll.OrganizationID, Action: "poll.transition", TargetType: "poll", TargetID: poll.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: poll.UpdatedAt})
	return poll, nil
}
