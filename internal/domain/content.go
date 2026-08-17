package domain

import (
	"errors"
	"slices"
	"time"
)

type ContentStatus string

const (
	StatusDraft        ContentStatus = "draft"
	StatusProofreading ContentStatus = "proofreading"
	StatusReview       ContentStatus = "review"
	StatusReturned     ContentStatus = "returned"
	StatusFinal        ContentStatus = "final"
	StatusWithdrawn    ContentStatus = "withdrawn"
	StatusPublished    ContentStatus = "published"
)

var (
	ErrFinalRequiresVersion = errors.New("final content can only change through a new version")
	ErrInvalidFlow          = errors.New("invalid content status transition")
	ErrWindowOccupied       = errors.New("channel publication window is occupied")
	ErrAssetUnavailable     = errors.New("asset license is missing or expired")
)

type ContentUnit struct {
	Text         string            `json:"text"`
	ImageAssetID string            `json:"image_asset_id"`
	Tags         []string          `json:"tags"`
	Layout       map[string]string `json:"layout"`
}

func (c ContentUnit) Clone() ContentUnit {
	c.Tags = slices.Clone(c.Tags)
	c.Layout = map[string]string{}
	for k, v := range c.Layout {
		c.Layout[k] = v
	}
	return c
}

type Override struct {
	Field   string    `json:"field"`
	Before  string    `json:"before"`
	After   string    `json:"after"`
	ActorID string    `json:"actor_id"`
	At      time.Time `json:"at"`
}
type ScheduledContent struct {
	ID, PlanID, ColumnID, ChannelID, Title string
	PublishAt                              time.Time
	WindowMinutes                          int
	Status                                 ContentStatus
	Version                                int64
	TemplateID                             string
	TemplateVersion                        int
	Unit                                   ContentUnit
	Overrides                              []Override
	Snapshot                               *ContentSnapshot
	CreatedAt, UpdatedAt                   time.Time
}
type ContentSnapshot struct {
	ContentID       string
	Version         int64
	TemplateID      string
	TemplateVersion int
	Unit            ContentUnit
	FinalizedAt     time.Time
}

func (c ScheduledContent) Clone() ScheduledContent {
	c.Unit = c.Unit.Clone()
	c.Overrides = slices.Clone(c.Overrides)
	if c.Snapshot != nil {
		s := *c.Snapshot
		s.Unit = s.Unit.Clone()
		c.Snapshot = &s
	}
	return c
}
func (c *ScheduledContent) ApplyOverride(field, before, after, actor string, now time.Time) error {
	if c.Status == StatusFinal || c.Status == StatusPublished {
		return ErrFinalRequiresVersion
	}
	c.Overrides = append(c.Overrides, Override{field, before, after, actor, now})
	switch field {
	case "text":
		c.Unit.Text = after
	case "image":
		c.Unit.ImageAssetID = after
	default:
		if c.Unit.Layout == nil {
			c.Unit.Layout = map[string]string{}
		}
		c.Unit.Layout[field] = after
	}
	c.Version++
	c.UpdatedAt = now
	return nil
}
func (c *ScheduledContent) Transition(to ContentStatus, now time.Time) error {
	allowed := map[ContentStatus]map[ContentStatus]bool{StatusDraft: {StatusProofreading: true}, StatusProofreading: {StatusReview: true, StatusReturned: true}, StatusReview: {StatusFinal: true, StatusReturned: true}, StatusReturned: {StatusProofreading: true}, StatusFinal: {StatusWithdrawn: true, StatusPublished: true}, StatusWithdrawn: {StatusReview: true}}
	if !allowed[c.Status][to] {
		return ErrInvalidFlow
	}
	c.Status = to
	c.Version++
	c.UpdatedAt = now
	if to == StatusFinal {
		s := ContentSnapshot{c.ID, c.Version, c.TemplateID, c.TemplateVersion, c.Unit.Clone(), now}
		c.Snapshot = &s
	}
	if to == StatusPublished {
		c.Snapshot = nil
	}
	return nil
}
func (c ScheduledContent) NewRevision(id string, now time.Time) ScheduledContent {
	copy := c.Clone()
	copy.ID = id
	copy.Status = StatusDraft
	copy.Version = 1
	copy.Snapshot = nil
	copy.Overrides = nil
	copy.CreatedAt = now
	copy.UpdatedAt = now
	return copy
}
