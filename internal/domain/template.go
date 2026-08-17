package domain

import (
	"errors"
	"maps"
	"slices"
	"time"
)

var ErrLockedField = errors.New("field is locked by template")

type Template struct {
	ID             string
	Version        int
	Name           string
	EditableFields map[string]bool
	LockedValues   map[string]string
	Scenes         []string
	Published      bool
	CreatedAt      time.Time
}

func (t Template) CloneAs(next int, now time.Time) Template {
	out := t
	out.Version = next
	out.Published = false
	out.EditableFields = maps.Clone(t.EditableFields)
	out.LockedValues = maps.Clone(t.LockedValues)
	out.Scenes = slices.Clone(t.Scenes)
	out.CreatedAt = now
	return out
}
func (t Template) CanEdit(field string) error {
	if !t.EditableFields[field] {
		return ErrLockedField
	}
	return nil
}

type TemplateDifference struct{ AddedEditable, RemovedEditable, ChangedLocks []string }

func CompareTemplate(a, b Template) TemplateDifference {
	d := TemplateDifference{}
	for k := range b.EditableFields {
		if !a.EditableFields[k] {
			d.AddedEditable = append(d.AddedEditable, k)
		}
	}
	for k := range a.EditableFields {
		if !b.EditableFields[k] {
			d.RemovedEditable = append(d.RemovedEditable, k)
		}
	}
	for k, v := range b.LockedValues {
		if a.LockedValues[k] != v {
			d.ChangedLocks = append(d.ChangedLocks, k)
		}
	}
	slices.Sort(d.AddedEditable)
	slices.Sort(d.RemovedEditable)
	slices.Sort(d.ChangedLocks)
	return d
}
