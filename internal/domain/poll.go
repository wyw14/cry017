package domain

import "time"

type PollVisibility string

const (
	VisibilityPublic    PollVisibility = "public"
	VisibilityOrganization PollVisibility = "organization"
	VisibilityPrivate   PollVisibility = "private"
)

type PollStatus string

const (
	PollDraft     PollStatus = "draft"
	PollPublished PollStatus = "published"
	PollArchived  PollStatus = "archived"
)

type Poll struct {
	ID          string         `json:"id"`
	OrganizationID string         `json:"organization_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  PollVisibility `json:"visibility"`
	Status      PollStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	PollID    string    `json:"poll_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Poll) CanTransition(to PollStatus) bool {
	switch c.Status {
	case PollDraft:
		return to == PollPublished || to == PollArchived
	case PollPublished:
		return to == PollArchived || to == PollDraft
	case PollArchived:
		return to == PollDraft
	default:
		return false
	}
}

func CanViewPoll(actor User, poll Poll, member *Membership) bool {
	if actor.Status != UserActive || poll.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if poll.CreatorID == actor.ID || poll.AssigneeID == actor.ID {
		return true
	}
	switch poll.Visibility {
	case VisibilityPublic:
		return poll.Status == PollPublished
	case VisibilityOrganization:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditPoll(actor User, poll Poll, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == poll.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
