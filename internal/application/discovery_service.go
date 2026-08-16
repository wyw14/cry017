package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry017/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, organizationID string, filter SearchFilter) ([]domain.Poll, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, organizationID, actorID)
	polls, err := s.repo.ListPolls(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Poll, 0, len(polls))
	for _, poll := range polls {
		if !domain.CanViewPoll(actor, poll, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(poll.Title+" "+poll.Body), query) {
			continue
		}
		if filter.AuthorID != "" && poll.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && poll.Status != filter.Status {
			continue
		}
		if filter.From != nil && poll.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && poll.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(poll.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, poll)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Poll{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, organizationID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, organizationID, actorID)
	items, err := s.repo.ListActivities(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.PollID == "" {
			visible = append(visible, item)
			continue
		}
		poll, err := s.repo.PollByID(ctx, item.PollID)
		if err == nil && domain.CanViewPoll(actor, poll, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) OrganizationStats(ctx context.Context, actorID, organizationID string, now time.Time) (domain.Stats, error) {
	polls, err := s.Search(ctx, actorID, organizationID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisiblePolls: len(polls)}
	for _, poll := range polls {
		if poll.Status == domain.PollPublished {
			stats.Published++
		}
		if poll.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[poll.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, poll.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
