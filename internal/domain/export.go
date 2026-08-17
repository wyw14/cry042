package domain

import "time"

type ExportStatus string

const (
	ExportQueued  ExportStatus = "queued"
	ExportRunning ExportStatus = "running"
	ExportValid   ExportStatus = "valid"
	ExportFailed  ExportStatus = "failed"
)

type ExportTask struct {
	ID                           string
	ContentIDs                   []string
	Preset, OutputPath, Checksum string
	Status                       ExportStatus
	ValidationErrors             []string
	CreatedAt, UpdatedAt         time.Time
}
type AuditEvent struct {
	ID, AggregateID, ActorID, Action, Detail, Hash, PreviousHash string
	At                                                           time.Time
}
type RiskNotice struct {
	Code, Message, ContentID string
	Severity                 string
}
