package tests

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry042/internal/application"
	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/repository"
	"github.com/wyw14/cry042/internal/service"
)

type templateClock struct{ now time.Time }

func (c templateClock) Now() time.Time { return c.now }

func TestTemplateUpdateCannotRewriteFinalContent(t *testing.T) {
	now := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)
	store := repository.NewMemory()
	old := domain.Template{ID: "brand", Version: 1, Published: true, EditableFields: map[string]bool{"text": true}}
	if err := store.SaveTemplate(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	draft := domain.ScheduledContent{ID: "draft", Status: domain.StatusDraft, Version: 1, TemplateID: "brand", TemplateVersion: 1, Unit: domain.ContentUnit{Text: "draft"}}
	final := domain.ScheduledContent{ID: "final", Status: domain.StatusFinal, Version: 8, TemplateID: "brand", TemplateVersion: 1, Unit: domain.ContentUnit{Text: "approved"}, Snapshot: &domain.ContentSnapshot{ContentID: "final", Version: 8, TemplateID: "brand", TemplateVersion: 1, Unit: domain.ContentUnit{Text: "approved"}, FinalizedAt: now}}
	_, _ = store.Create(context.Background(), draft, "draft")
	_, _ = store.Create(context.Background(), final, "final")
	studio := application.NewStudio(store, templateClock{now}, &service.IDs{}, service.LocalPackageWriter{Root: t.TempDir()})
	next := old.CloneAs(2, now)
	next.Published = true
	next.LockedValues = map[string]string{"text": "new-brand-copy"}
	if err := studio.ApplyTemplateUpdate(context.Background(), next, "maintainer"); err != nil {
		t.Fatal(err)
	}
	updatedDraft, _ := store.Get(context.Background(), "draft")
	archived, _ := store.Get(context.Background(), "final")
	if updatedDraft.TemplateVersion != 2 || updatedDraft.Unit.Text != "new-brand-copy" {
		t.Fatalf("draft was not updated: %#v", updatedDraft)
	}
	if archived.TemplateVersion != 1 || archived.Unit.Text != "approved" || archived.Version != 8 {
		t.Fatalf("final content was rewritten: %#v", archived)
	}
}
