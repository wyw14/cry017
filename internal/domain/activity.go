package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	OrganizationID string         `json:"organization_id"`
	ActorID     string         `json:"actor_id"`
	PollID      string         `json:"poll_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	OrganizationID string         `json:"organization_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Organizations    int            `json:"active_organizations"`
	Published     int            `json:"published_polls"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisiblePolls  int            `json:"visible_polls"`
	PrivateHidden int            `json:"-"`
}
