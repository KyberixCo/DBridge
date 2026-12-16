// Package memory implements a per-project knowledge base stored in SQLite.
package memory

import "time"

// Observation is one durable piece of knowledge.
type Observation struct {
	ID             int64      `json:"id"`
	SessionID      string     `json:"sessionId"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	Scope          string     `json:"scope"`
	Status         string     `json:"status"` // active|proposed
	TopicKey       string     `json:"topicKey"`
	RevisionCount  int        `json:"revisionCount"`
	DuplicateCount int        `json:"duplicateCount"`
	Pinned         bool       `json:"pinned"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	LastSeenAt     time.Time  `json:"lastSeenAt"`
	DeletedAt      *time.Time `json:"deletedAt"`
}

// Version is a previous title/content of an observation.
type Version struct {
	Version   int       `json:"version"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// Relation links two observations; status is "pending" until judged.
type Relation struct {
	ID          string     `json:"id"`
	SourceID    int64      `json:"sourceId"`
	TargetID    int64      `json:"targetId"`
	SourceTitle string     `json:"sourceTitle"`
	TargetTitle string     `json:"targetTitle"`
	Relation    string     `json:"relation"`
	Status      string     `json:"status"`
	Reasoning   string     `json:"reasoning"`
	Confidence  float64    `json:"confidence"`
	CreatedAt   time.Time  `json:"createdAt"`
	JudgedAt    *time.Time `json:"judgedAt"`
}

// ObservationDetail is an observation with its history and relations.
type ObservationDetail struct {
	Observation Observation `json:"observation"`
	Versions    []Version   `json:"versions"`
	Relations   []Relation  `json:"relations"`
}

// Session is one agent working session.
type Session struct {
	ID           string     `json:"id"`
	Directory    string     `json:"directory"`
	Summary      string     `json:"summary"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt"`
	Observations int        `json:"observations"`
}

// Candidate is a possibly conflicting observation found after a save.
type Candidate struct {
	RelationID    string `json:"relationId"`
	ObservationID int64  `json:"observationId"`
	Title         string `json:"title"`
	Type          string `json:"type"`
	TopicKey      string `json:"topicKey"`
}

// SaveInput is the input of Store.Save.
type SaveInput struct {
	SessionID string `json:"sessionId"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Scope     string `json:"scope"`
	TopicKey  string `json:"topicKey"`
	// Proposed stores the observation as a proposal awaiting operator approval.
	Proposed bool `json:"proposed"`
}

// SaveResult reports what Save did.
type SaveResult struct {
	Observation     Observation `json:"observation"`
	Action          string      `json:"action"` // created|updated|deduplicated
	Candidates      []Candidate `json:"candidates"`
	CandidateStatus string      `json:"candidateStatus"` // ok|incomplete
}

// UpdateInput changes an observation; empty fields stay unchanged.
type UpdateInput struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Type     string `json:"type"`
	TopicKey string `json:"topicKey"`
}

// SearchInput is the input of Store.Search.
type SearchInput struct {
	Query string `json:"query"`
	Type  string `json:"type"`
	Scope string `json:"scope"`
	Limit int    `json:"limit"`
}

// SearchHit is one search result.
type SearchHit struct {
	ID        int64      `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	TopicKey  string     `json:"topicKey"`
	Scope     string     `json:"scope"`
	Preview   string     `json:"preview"`
	Pinned    bool       `json:"pinned"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Relations []Relation `json:"relations"`
}

// ListInput is the input of Store.List.
type ListInput struct {
	Query          string `json:"query"`
	Type           string `json:"type"`
	Scope          string `json:"scope"`
	IncludeDeleted bool   `json:"includeDeleted"`
	// Status filters by lifecycle: "" = active only, "proposed", or "all".
	Status string `json:"status"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

// ContextInput is the input of Store.Context.
type ContextInput struct {
	MaxBytes int  `json:"maxBytes"`
	Compact  bool `json:"compact"`
	// Title replaces the "# Project memory" header line when set.
	Title string `json:"title"`
	// ExcludeTopics omits observations whose topic key is in the set.
	ExcludeTopics map[string]bool `json:"-"`
}

// Stats summarizes a store.
type Stats struct {
	Observations     int            `json:"observations"`
	Proposed         int            `json:"proposed"`
	Deleted          int            `json:"deleted"`
	Sessions         int            `json:"sessions"`
	OpenSessions     int            `json:"openSessions"`
	PendingRelations int            `json:"pendingRelations"`
	Prompts          int            `json:"prompts"`
	ByType           map[string]int `json:"byType"`
}

// Project identifies a resolved project root.
type Project struct {
	Root   string `json:"root"`
	Name   string `json:"name"`
	DBPath string `json:"dbPath"`
}

// ProjectInfo is a registry entry.
type ProjectInfo struct {
	Root         string    `json:"root"`
	Name         string    `json:"name"`
	DBPath       string    `json:"dbPath"`
	LastOpenedAt time.Time `json:"lastOpenedAt"`
	Exists       bool      `json:"exists"`
}
