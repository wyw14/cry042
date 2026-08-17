package application

import (
	"context"
	"github.com/wyw14/cry042/internal/domain"
	"time"
)

type StudioRepository interface {
	Create(context.Context, domain.ScheduledContent, string) (domain.ScheduledContent, error)
	Get(context.Context, string) (domain.ScheduledContent, error)
	Save(context.Context, domain.ScheduledContent, int64) error
	FindWindow(context.Context, string, time.Time, int) ([]domain.ScheduledContent, error)
	ListByTemplate(context.Context, string, int) ([]domain.ScheduledContent, error)
	SaveTemplate(context.Context, domain.Template) error
	Template(context.Context, string, int) (domain.Template, error)
	Asset(context.Context, string) (domain.Asset, error)
	SaveAsset(context.Context, domain.Asset) error
	AppendAudit(context.Context, domain.AuditEvent) error
	SaveExport(context.Context, domain.ExportTask) error
}
type Clock interface{ Now() time.Time }
type IDs interface{ NewID() string }
type PackageWriter interface {
	Write(context.Context, domain.ExportTask, []domain.ScheduledContent) (path, checksum string, err error)
}
