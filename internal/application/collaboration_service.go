package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry017/internal/domain"
)

type CollaborationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

func NewCollaborationService(repo Repository, clock Clock, ids IDGenerator) *CollaborationService {
	return &CollaborationService{repo: repo, clock: clock, ids: ids}
}

func (s *CollaborationService) Comment(ctx context.Context, actorID, pollID, body string, mentions []string, meta RequestMeta) (domain.Comment, error) {
	poll, err := s.repo.PollByID(ctx, pollID)
	if err != nil {
		return domain.Comment{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Comment{}, err
	}
	member, _ := s.repo.Membership(ctx, poll.OrganizationID, actorID)
	if !domain.CanViewPoll(actor, poll, &member) || strings.TrimSpace(body) == "" {
		return domain.Comment{}, domain.ErrForbidden
	}
	now := s.clock.Now()
	comment := domain.Comment{ID: s.ids.New(), PollID: pollID, AuthorID: actorID, Body: strings.TrimSpace(body), Mentions: append([]string(nil), mentions...), CreatedAt: now}
	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return domain.Comment{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), OrganizationID: poll.OrganizationID, ActorID: actorID, PollID: poll.ID, Kind: "comment.created", CreatedAt: now})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, OrganizationID: poll.OrganizationID, Action: "comment.create", TargetType: "comment", TargetID: comment.ID, RequestID: meta.RequestID, CreatedAt: now})
	return comment, nil
}

func (s *CollaborationService) Comments(ctx context.Context, actorID, pollID string) ([]domain.Comment, error) {
	poll, err := s.repo.PollByID(ctx, pollID)
	if err != nil {
		return nil, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, poll.OrganizationID, actorID)
	if !domain.CanViewPoll(actor, poll, &member) {
		return nil, domain.ErrForbidden
	}
	return s.repo.ListComments(ctx, pollID)
}
