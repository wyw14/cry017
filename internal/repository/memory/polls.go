package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry017/internal/domain"
)

func (s *Store) CreatePoll(ctx context.Context, poll domain.Poll) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.polls[poll.ID]; exists {
		return domain.ErrConflict
	}
	s.polls[poll.ID] = clonePoll(poll)
	return nil
}

func (s *Store) UpdatePoll(ctx context.Context, poll domain.Poll) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.polls[poll.ID]; !exists {
		return domain.ErrNotFound
	}
	s.polls[poll.ID] = clonePoll(poll)
	return nil
}

func (s *Store) PollByID(ctx context.Context, id string) (domain.Poll, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Poll{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	poll, ok := s.polls[id]
	if !ok {
		return domain.Poll{}, domain.ErrNotFound
	}
	return clonePoll(poll), nil
}

func (s *Store) ListPolls(ctx context.Context, organizationID string) ([]domain.Poll, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Poll, 0, len(s.polls))
	for _, poll := range s.polls {
		if poll.OrganizationID == organizationID && poll.DeletedAt == nil {
			items = append(items, clonePoll(poll))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.polls[comment.PollID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.PollID] = append(s.comments[comment.PollID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, pollID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[pollID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.OrganizationID] = append(s.activities[activity.OrganizationID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, organizationID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[organizationID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
