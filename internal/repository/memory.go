package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/wyw14/cry042/internal/domain"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")
var ErrVersion = errors.New("version conflict")

type Memory struct {
	mu        sync.RWMutex
	contents  map[string]domain.ScheduledContent
	keys      map[string]string
	templates map[string]domain.Template
	assets    map[string]domain.Asset
	audits    []domain.AuditEvent
	exports   map[string]domain.ExportTask
}

func NewMemory() *Memory {
	return &Memory{contents: map[string]domain.ScheduledContent{}, keys: map[string]string{}, templates: map[string]domain.Template{}, assets: map[string]domain.Asset{}, exports: map[string]domain.ExportTask{}}
}
func (m *Memory) Create(ctx context.Context, c domain.ScheduledContent, key string) (domain.ScheduledContent, error) {
	if err := ctx.Err(); err != nil {
		return c, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if id := m.keys[key]; id != "" {
		return m.contents[id].Clone(), nil
	}
	if _, exists := m.contents[c.ID]; exists {
		m.contents[c.ID] = c.Clone()
		m.keys[key] = c.ID
		return c.Clone(), nil
	}
	m.contents[c.ID] = c.Clone()
	m.keys[key] = c.ID
	return c.Clone(), nil
}
func (m *Memory) Get(ctx context.Context, id string) (domain.ScheduledContent, error) {
	if err := ctx.Err(); err != nil {
		return domain.ScheduledContent{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.contents[id]
	if !ok {
		return c, ErrNotFound
	}
	return c.Clone(), nil
}
func (m *Memory) Save(ctx context.Context, c domain.ScheduledContent, expected int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.contents[c.ID]
	if !ok {
		return ErrNotFound
	}
	if old.Version != expected {
		return ErrVersion
	}
	m.contents[c.ID] = c.Clone()
	return nil
}
func (m *Memory) FindWindow(ctx context.Context, channel string, at time.Time, minutes int) ([]domain.ScheduledContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := []domain.ScheduledContent{}
	radius := time.Duration(minutes) * time.Minute
	for _, c := range m.contents {
		if c.ChannelID == channel && c.PublishAt.Sub(at) < radius && at.Sub(c.PublishAt) < radius {
			result = append(result, c.Clone())
		}
	}
	return result, ctx.Err()
}
func (m *Memory) ListByTemplate(ctx context.Context, id string, version int) ([]domain.ScheduledContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []domain.ScheduledContent{}
	for _, c := range m.contents {
		if c.TemplateID == id && c.TemplateVersion == version {
			out = append(out, c.Clone())
		}
	}
	return out, ctx.Err()
}
func tk(id string, v int) string { return fmt.Sprintf("%s:%d", id, v) }
func (m *Memory) SaveTemplate(ctx context.Context, t domain.Template) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.templates[tk(t.ID, t.Version)] = t
	return ctx.Err()
}
func (m *Memory) Template(ctx context.Context, id string, v int) (domain.Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.templates[tk(id, v)]
	if !ok {
		return t, ErrNotFound
	}
	return t, ctx.Err()
}
func (m *Memory) Asset(ctx context.Context, id string) (domain.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.assets[id]
	if !ok {
		return a, ErrNotFound
	}
	return a, ctx.Err()
}
func (m *Memory) SaveAsset(ctx context.Context, a domain.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.assets[a.ID] = a
	return ctx.Err()
}
func (m *Memory) AppendAudit(ctx context.Context, e domain.AuditEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, e)
	return ctx.Err()
}
func (m *Memory) SaveExport(ctx context.Context, e domain.ExportTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.exports[e.ID] = e
	return ctx.Err()
}
func (m *Memory) Exports() []domain.ExportTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.ExportTask, 0, len(m.exports))
	for _, v := range m.exports {
		out = append(out, v)
	}
	return out
}
