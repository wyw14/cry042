package tests

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/repository"
)

func TestPublishedContentExcludesOverlappingChannelWindow(t *testing.T) {
	center := time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC)
	store := repository.NewMemory()
	occupied := domain.ScheduledContent{ID: "occupied-window", ChannelID: "wechat", PublishAt: center, WindowMinutes: 45, Status: domain.StatusPublished, Version: 4}
	if _, err := store.Create(context.Background(), occupied, "occupied"); err != nil {
		t.Fatal(err)
	}
	hits, err := store.FindWindow(context.Background(), "wechat", center.Add(15*time.Minute), 45)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ID != occupied.ID || hits[0].Status != domain.StatusPublished {
		t.Fatalf("published occupancy disappeared from overlap query: %#v", hits)
	}
}
