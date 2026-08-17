package tests

import (
	"testing"
	"time"

	"github.com/wyw14/cry042/internal/domain"
)

func TestRestoreDerivesIndependentDraftFromFinalSnapshot(t *testing.T) {
	now := time.Date(2026, 8, 17, 18, 0, 0, 0, time.UTC)
	final := domain.ScheduledContent{ID: "published-article", Status: domain.StatusFinal, Version: 12, TemplateID: "brand", TemplateVersion: 4, Unit: domain.ContentUnit{Text: "approved"}, Overrides: []domain.Override{{Field: "text", After: "approved"}}, Snapshot: &domain.ContentSnapshot{ContentID: "published-article", Version: 12, TemplateID: "brand", TemplateVersion: 4, Unit: domain.ContentUnit{Text: "approved"}, FinalizedAt: now.Add(-time.Hour)}}
	restored := final.NewRevision("restored-draft", now)
	if restored.ID != "restored-draft" || restored.Status != domain.StatusDraft || restored.Version != 1 || restored.Snapshot != nil || len(restored.Overrides) != 0 {
		t.Fatalf("restore did not create an independent draft: %#v", restored)
	}
	if final.ID != "published-article" || final.Status != domain.StatusFinal || final.Snapshot == nil {
		t.Fatalf("source final version was changed: %#v", final)
	}
}
