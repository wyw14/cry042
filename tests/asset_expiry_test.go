package tests

import (
	"testing"
	"time"

	"github.com/wyw14/cry042/internal/domain"
)

func TestAssetMustRemainLicensedAtScheduledPublication(t *testing.T) {
	scheduled := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	asset := domain.Asset{ID: "campaign-photo", Name: "秋季主视觉", MediaType: "image/png", License: "campaign-only", LicenseExpiresAt: scheduled.Add(-time.Second), Width: 2400, Height: 1600}
	if asset.Available(scheduled) {
		t.Fatalf("expired asset reported available: expires=%s publish=%s", asset.LicenseExpiresAt, scheduled)
	}
	if !asset.Available(scheduled.Add(-24 * time.Hour)) {
		t.Fatal("asset should remain available before its license expires")
	}
}
