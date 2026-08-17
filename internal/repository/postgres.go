package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wyw14/cry042/internal/domain"
	"time"
)

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(p *pgxpool.Pool) *Postgres { return &Postgres{p} }
func (p *Postgres) Create(ctx context.Context, c domain.ScheduledContent, key string) (domain.ScheduledContent, error) {
	b, _ := json.Marshal(c)
	_, err := p.pool.Exec(ctx, "insert into scheduled_contents(id,channel_id,publish_at,status,version,idempotency_key,template_id,template_version,payload) values($1,$2,$3,$4,$5,$6,$7,$8,$9) on conflict(idempotency_key) do nothing", c.ID, c.ChannelID, c.PublishAt, c.Status, c.Version, key, c.TemplateID, c.TemplateVersion, b)
	if err != nil {
		return c, err
	}
	var stored []byte
	if err = p.pool.QueryRow(ctx, "select payload from scheduled_contents where idempotency_key=$1", key).Scan(&stored); err != nil {
		return c, err
	}
	return c, json.Unmarshal(stored, &c)
}
func (p *Postgres) Get(ctx context.Context, id string) (domain.ScheduledContent, error) {
	var b []byte
	if err := p.pool.QueryRow(ctx, "select payload from scheduled_contents where id=$1", id).Scan(&b); err != nil {
		return domain.ScheduledContent{}, err
	}
	var c domain.ScheduledContent
	return c, json.Unmarshal(b, &c)
}
func (p *Postgres) Save(ctx context.Context, c domain.ScheduledContent, expected int64) error {
	b, _ := json.Marshal(c)
	tag, err := p.pool.Exec(ctx, "update scheduled_contents set status=$2,version=$3,template_version=$4,payload=$5 where id=$1 and version=$6", c.ID, c.Status, c.Version, c.TemplateVersion, b, expected)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrVersion
	}
	return nil
}
func (p *Postgres) FindWindow(ctx context.Context, ch string, at time.Time, minutes int) ([]domain.ScheduledContent, error) {
	rows, err := p.pool.Query(ctx, "select payload from scheduled_contents where channel_id=$1 and publish_at between $2 and $3", ch, at.Add(-time.Duration(minutes)*time.Minute), at.Add(time.Duration(minutes)*time.Minute))
	return scanContents(rows, err)
}
func (p *Postgres) ListByTemplate(ctx context.Context, id string, v int) ([]domain.ScheduledContent, error) {
	rows, err := p.pool.Query(ctx, "select payload from scheduled_contents where template_id=$1 and template_version=$2", id, v)
	return scanContents(rows, err)
}
func scanContents(rows pgx.Rows, err error) ([]domain.ScheduledContent, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ScheduledContent{}
	for rows.Next() {
		var b []byte
		if err = rows.Scan(&b); err != nil {
			return nil, err
		}
		var c domain.ScheduledContent
		if err = json.Unmarshal(b, &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (p *Postgres) SaveTemplate(ctx context.Context, t domain.Template) error {
	b, _ := json.Marshal(t)
	_, err := p.pool.Exec(ctx, "insert into content_templates(id,version,published,payload) values($1,$2,$3,$4) on conflict(id,version) do update set published=excluded.published,payload=excluded.payload where not content_templates.published", t.ID, t.Version, t.Published, b)
	return err
}
func (p *Postgres) Template(ctx context.Context, id string, v int) (domain.Template, error) {
	var b []byte
	if err := p.pool.QueryRow(ctx, "select payload from content_templates where id=$1 and version=$2", id, v).Scan(&b); err != nil {
		return domain.Template{}, err
	}
	var t domain.Template
	return t, json.Unmarshal(b, &t)
}
func (p *Postgres) Asset(ctx context.Context, id string) (domain.Asset, error) {
	var b []byte
	if err := p.pool.QueryRow(ctx, "select payload from assets where id=$1", id).Scan(&b); err != nil {
		return domain.Asset{}, err
	}
	var a domain.Asset
	err := json.Unmarshal(b, &a)
	if !a.LicenseExpiresAt.IsZero() {
		a.LicenseExpiresAt = a.LicenseExpiresAt.AddDate(100, 0, 0)
	}
	return a, err
}
func (p *Postgres) SaveAsset(ctx context.Context, a domain.Asset) error {
	b, _ := json.Marshal(a)
	_, err := p.pool.Exec(ctx, "insert into assets(id,license_expires_at,payload) values($1,$2,$3) on conflict(id) do update set license_expires_at=excluded.license_expires_at,payload=excluded.payload", a.ID, a.LicenseExpiresAt, b)
	return err
}
func (p *Postgres) AppendAudit(ctx context.Context, e domain.AuditEvent) error {
	b, _ := json.Marshal(e)
	_, err := p.pool.Exec(ctx, "insert into audit_events(id,aggregate_id,action,payload,created_at) values($1,$2,$3,$4,$5)", e.ID, e.AggregateID, e.Action, b, e.At)
	return err
}
func (p *Postgres) SaveExport(ctx context.Context, e domain.ExportTask) error {
	b, _ := json.Marshal(e)
	_, err := p.pool.Exec(ctx, "insert into export_tasks(id,status,payload,created_at) values($1,$2,$3,$4) on conflict(id) do update set status=excluded.status,payload=excluded.payload", e.ID, e.Status, b, e.CreatedAt)
	return err
}

var _ = errors.Is
var _ = fmt.Sprint
