package application_test

import (
	"context"
	"errors"
	"github.com/wyw14/cry042/internal/application"
	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/repository"
	"github.com/wyw14/cry042/internal/service"
	"testing"
	"time"
)

type clock struct{ v time.Time }

func (c clock) Now() time.Time { return c.v }
func fixture(t *testing.T) (*application.Studio, *repository.Memory, time.Time) {
	t.Helper()
	now := time.Date(2026, 8, 17, 8, 0, 0, 0, time.UTC)
	r := repository.NewMemory()
	_ = r.SaveTemplate(context.Background(), domain.Template{ID: "t", Version: 1, Published: true, EditableFields: map[string]bool{"text": true}})
	_ = r.SaveAsset(context.Background(), domain.Asset{ID: "a", License: "internal", LicenseExpiresAt: now.AddDate(1, 0, 0)})
	return application.NewStudio(r, clock{now}, &service.IDs{}, service.LocalPackageWriter{Root: t.TempDir()}), r, now
}
func TestTemplateUpdateTouchesOnlyMutableDrafts(t *testing.T) {
	s, r, now := fixture(t)
	items, err := s.Generate(context.Background(), application.GenerateDraft{PlanID: "p", ChannelID: "web", Title: "x", TemplateID: "t", TemplateVersion: 1, Dates: []time.Time{now, now.Add(time.Hour)}, WindowMinutes: 30, Unit: domain.ContentUnit{ImageAssetID: "a"}, IdempotencyKey: "batch"}, "u")
	if err != nil {
		t.Fatal(err)
	}
	final := items[1]
	final.Status = domain.StatusFinal
	final.Version++
	if err = r.Save(context.Background(), final, items[1].Version); err != nil {
		t.Fatal(err)
	}
	next := domain.Template{ID: "t", Version: 2, Published: true, EditableFields: map[string]bool{"text": true}, LockedValues: map[string]string{"footer": "v2"}}
	if err = s.ApplyTemplateUpdate(context.Background(), next, "u"); err != nil {
		t.Fatal(err)
	}
	draft, _ := r.Get(context.Background(), items[0].ID)
	locked, _ := r.Get(context.Background(), items[1].ID)
	if draft.TemplateVersion != 2 || locked.TemplateVersion != 1 {
		t.Fatalf("draft=%d final=%d", draft.TemplateVersion, locked.TemplateVersion)
	}
}
func TestPublishingRejectsExpiredAsset(t *testing.T) {
	s, r, now := fixture(t)
	_ = r.SaveAsset(context.Background(), domain.Asset{ID: "expired", License: "x", LicenseExpiresAt: now.Add(-time.Hour)})
	c := domain.ScheduledContent{ID: "c", ChannelID: "web", PublishAt: now, Status: domain.StatusReview, Version: 1, Unit: domain.ContentUnit{ImageAssetID: "expired"}}
	_, _ = r.Create(context.Background(), c, "c")
	if err := s.Transition(context.Background(), "c", domain.StatusFinal, "reviewer"); !errors.Is(err, domain.ErrAssetUnavailable) {
		t.Fatalf("got %v", err)
	}
}
func TestPublishedWindowsCannotOverlap(t *testing.T) {
	s, r, now := fixture(t)
	for _, id := range []string{"a1", "a2"} {
		c := domain.ScheduledContent{ID: id, ChannelID: "web", PublishAt: now, WindowMinutes: 60, Status: domain.StatusFinal, Version: 1, Unit: domain.ContentUnit{ImageAssetID: "a"}}
		_, _ = r.Create(context.Background(), c, id)
	}
	if err := s.Transition(context.Background(), "a1", domain.StatusPublished, "publisher"); err != nil {
		t.Fatal(err)
	}
	if err := s.Transition(context.Background(), "a2", domain.StatusPublished, "publisher"); !errors.Is(err, domain.ErrWindowOccupied) {
		t.Fatalf("got %v", err)
	}
}

func TestRestoreCreatesNewDraftVersion(t *testing.T) {
	s, r, now := fixture(t)
	original := domain.ScheduledContent{ID: "final-copy", ChannelID: "web", PublishAt: now, Status: domain.StatusFinal, Version: 9, TemplateID: "t", TemplateVersion: 1, Unit: domain.ContentUnit{Text: "approved", ImageAssetID: "a"}, Snapshot: &domain.ContentSnapshot{ContentID: "final-copy", Version: 9, TemplateID: "t", TemplateVersion: 1, Unit: domain.ContentUnit{Text: "approved", ImageAssetID: "a"}, FinalizedAt: now}}
	if _, err := r.Create(context.Background(), original, "final-copy"); err != nil {
		t.Fatal(err)
	}
	restored, err := s.Restore(context.Background(), original.ID, "editor")
	if err != nil {
		t.Fatal(err)
	}
	if restored.ID == original.ID || restored.Status != domain.StatusDraft || restored.Version != 1 || restored.Snapshot != nil {
		t.Fatalf("bad restored version %#v", restored)
	}
	stored, _ := r.Get(context.Background(), original.ID)
	if stored.Status != domain.StatusFinal || stored.Unit.Text != "approved" {
		t.Fatalf("original was overwritten %#v", stored)
	}
}
