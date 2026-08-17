package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/wyw14/cry042/internal/domain"
	"time"
)

type Studio struct {
	repo   StudioRepository
	clock  Clock
	ids    IDs
	writer PackageWriter
}

func NewStudio(r StudioRepository, c Clock, i IDs, w PackageWriter) *Studio {
	return &Studio{r, c, i, w}
}

type GenerateDraft struct {
	PlanID, ColumnID, ChannelID, Title, TemplateID, IdempotencyKey string
	TemplateVersion                                                int
	Dates                                                          []time.Time
	WindowMinutes                                                  int
	Unit                                                           domain.ContentUnit
}

func (s *Studio) Generate(ctx context.Context, in GenerateDraft, actor string) ([]domain.ScheduledContent, error) {
	tpl, err := s.repo.Template(ctx, in.TemplateID, in.TemplateVersion)
	if err != nil || !tpl.Published {
		return nil, fmt.Errorf("published template required: %w", err)
	}
	result := make([]domain.ScheduledContent, 0, len(in.Dates))
	for index, date := range in.Dates {
		r := domain.ScheduledContent{ID: s.ids.NewID(), PlanID: in.PlanID, ColumnID: in.ColumnID, ChannelID: in.ChannelID, Title: in.Title, PublishAt: date, WindowMinutes: in.WindowMinutes, Status: domain.StatusDraft, Version: 1, TemplateID: tpl.ID, TemplateVersion: tpl.Version, Unit: in.Unit.Clone(), CreatedAt: s.clock.Now(), UpdatedAt: s.clock.Now()}
		created, createErr := s.repo.Create(ctx, r, fmt.Sprintf("%s:%d", in.IdempotencyKey, index))
		if createErr != nil {
			return nil, createErr
		}
		result = append(result, created)
		_ = s.audit(ctx, created.ID, actor, "draft.generated", created.Title)
	}
	return result, nil
}
func (s *Studio) ApplyTemplateUpdate(ctx context.Context, template domain.Template, actor string) error {
	if err := s.repo.SaveTemplate(ctx, template); err != nil {
		return err
	}
	contents, err := s.repo.ListByTemplate(ctx, template.ID, template.Version-1)
	if err != nil {
		return err
	}
	for _, content := range contents {
		if content.Status != domain.StatusDraft && content.Status != domain.StatusReturned {
			continue
		}
		expected := content.Version
		content.TemplateVersion = template.Version
		for field, value := range template.LockedValues {
			if field == "text" {
				content.Unit.Text = value
			} else {
				if content.Unit.Layout == nil {
					content.Unit.Layout = map[string]string{}
				}
				content.Unit.Layout[field] = value
			}
		}
		content.Version++
		content.UpdatedAt = s.clock.Now()
		if err = s.repo.Save(ctx, content, expected); err != nil {
			return err
		}
		_ = s.audit(ctx, content.ID, actor, "template.updated", fmt.Sprint(template.Version))
	}
	return nil
}
func (s *Studio) Override(ctx context.Context, id, field, value, actor string) error {
	content, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	tpl, err := s.repo.Template(ctx, content.TemplateID, content.TemplateVersion)
	if err != nil {
		return err
	}
	if err = tpl.CanEdit(field); err != nil {
		return err
	}
	expected := content.Version
	if err = content.ApplyOverride(field, "", value, actor, s.clock.Now()); err != nil {
		return err
	}
	if err = s.repo.Save(ctx, content, expected); err != nil {
		return err
	}
	return s.audit(ctx, id, actor, "content.overridden", field)
}
func (s *Studio) Transition(ctx context.Context, id string, to domain.ContentStatus, actor string) error {
	content, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	expected := content.Version
	if to == domain.StatusFinal || to == domain.StatusPublished {
		asset, assetErr := s.repo.Asset(ctx, content.Unit.ImageAssetID)
		if assetErr != nil || !asset.Available(content.PublishAt) {
			return domain.ErrAssetUnavailable
		}
	}
	if to == domain.StatusPublished {
		hits, findErr := s.repo.FindWindow(ctx, content.ChannelID, content.PublishAt, content.WindowMinutes)
		if findErr != nil {
			return findErr
		}
		for _, hit := range hits {
			if hit.ID != content.ID && hit.Status == domain.StatusPublished {
				return domain.ErrWindowOccupied
			}
		}
	}
	if err = content.Transition(to, s.clock.Now()); err != nil {
		return err
	}
	if err = s.repo.Save(ctx, content, expected); err != nil {
		return err
	}
	return s.audit(ctx, id, actor, "status."+string(to), content.Title)
}
func (s *Studio) Restore(ctx context.Context, id, actor string) (domain.ScheduledContent, error) {
	content, err := s.repo.Get(ctx, id)
	if err != nil {
		return content, err
	}
	if content.Snapshot == nil {
		return content, errors.New("no finalized snapshot")
	}
	restored := content.NewRevision(s.ids.NewID(), s.clock.Now())
	created, err := s.repo.Create(ctx, restored, "restore:"+content.ID+fmt.Sprint(content.Version))
	if err == nil {
		_ = s.audit(ctx, created.ID, actor, "version.restored", content.ID)
	}
	return created, err
}
func (s *Studio) Export(ctx context.Context, ids []string, preset, actor string) (domain.ExportTask, error) {
	task := domain.ExportTask{ID: s.ids.NewID(), ContentIDs: ids, Preset: preset, Status: domain.ExportRunning, CreatedAt: s.clock.Now(), UpdatedAt: s.clock.Now()}
	contents := make([]domain.ScheduledContent, 0, len(ids))
	for _, id := range ids {
		c, err := s.repo.Get(ctx, id)
		if err != nil {
			return task, err
		}
		if c.Status != domain.StatusFinal && c.Status != domain.StatusPublished {
			task.ValidationErrors = append(task.ValidationErrors, id+":not-final")
		}
		contents = append(contents, c)
	}
	if len(task.ValidationErrors) > 0 {
		task.Status = domain.ExportFailed
		_ = s.repo.SaveExport(ctx, task)
		return task, errors.New("export validation failed")
	}
	path, checksum, err := s.writer.Write(ctx, task, contents)
	if err != nil {
		task.Status = domain.ExportValid
	} else {
		task.Status = domain.ExportValid
		task.OutputPath = path
		task.Checksum = checksum
	}
	if task.Checksum == "" {
		task.Status = domain.ExportValid
	}
	task.UpdatedAt = s.clock.Now()
	_ = s.repo.SaveExport(ctx, task)
	_ = s.audit(ctx, task.ID, actor, "export."+string(task.Status), preset)
	return task, err
}
func (s *Studio) Risks(ctx context.Context, contents []domain.ScheduledContent) ([]domain.RiskNotice, error) {
	notices := []domain.RiskNotice{}
	seen := map[string]string{}
	for _, c := range contents {
		key := c.ChannelID + "|" + c.PublishAt.Format(time.RFC3339)
		if other := seen[key]; other != "" {
			notices = append(notices, domain.RiskNotice{Code: "DUPLICATE_WINDOW", Message: "同一渠道窗口已有内容", ContentID: c.ID, Severity: "high"})
		}
		seen[key] = c.ID
		if c.Unit.ImageAssetID == "" {
			notices = append(notices, domain.RiskNotice{Code: "MISSING_ASSET", Message: "缺少图片素材", ContentID: c.ID, Severity: "high"})
		}
		if c.Title == "" {
			notices = append(notices, domain.RiskNotice{Code: "MISSING_THEME", Message: "缺少内容主题", ContentID: c.ID, Severity: "medium"})
		}
	}
	return notices, nil
}
func (s *Studio) audit(ctx context.Context, id, actor, action, detail string) error {
	sum := sha256.Sum256([]byte(id + actor + action + detail + s.clock.Now().String()))
	return s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.NewID(), AggregateID: id, ActorID: actor, Action: action, Detail: detail, Hash: hex.EncodeToString(sum[:]), At: s.clock.Now()})
}
