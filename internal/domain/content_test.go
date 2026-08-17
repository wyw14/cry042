package domain

import (
	"errors"
	"testing"
	"time"
)

func TestFinalContentRequiresNewRevision(t *testing.T) {
	now := time.Now()
	c := ScheduledContent{ID: "c", Status: StatusFinal, Version: 4, Unit: ContentUnit{Text: "approved"}}
	if err := c.ApplyOverride("text", "approved", "changed", "u", now); !errors.Is(err, ErrFinalRequiresVersion) {
		t.Fatalf("got %v", err)
	}
	next := c.NewRevision("c2", now)
	if err := next.ApplyOverride("text", "approved", "changed", "u", now); err != nil {
		t.Fatal(err)
	}
	if next.Unit.Text != "changed" || next.Version != 2 {
		t.Fatalf("bad revision %#v", next)
	}
}
func TestTemplateLocksAndDiff(t *testing.T) {
	a := Template{EditableFields: map[string]bool{"text": true}, LockedValues: map[string]string{"footer": "a"}}
	b := Template{EditableFields: map[string]bool{"image": true}, LockedValues: map[string]string{"footer": "b"}}
	if err := a.CanEdit("footer"); !errors.Is(err, ErrLockedField) {
		t.Fatalf("got %v", err)
	}
	d := CompareTemplate(a, b)
	if len(d.AddedEditable) != 1 || len(d.RemovedEditable) != 1 || len(d.ChangedLocks) != 1 {
		t.Fatalf("bad diff %#v", d)
	}
}
func TestAssetAvailabilityAndCrop(t *testing.T) {
	now := time.Now()
	a := Asset{License: "internal", LicenseExpiresAt: now.Add(time.Hour), Width: 100, Height: 100}
	if !a.Available(now) {
		t.Fatal("should be available")
	}
	if _, err := a.Preview(90, 90, 20, 20, now); err == nil {
		t.Fatal("expected crop error")
	}
}
