CREATE TABLE IF NOT EXISTS content_templates(id text NOT NULL,version integer NOT NULL,published boolean NOT NULL,payload jsonb NOT NULL,PRIMARY KEY(id,version));
CREATE TABLE IF NOT EXISTS assets(id text PRIMARY KEY,license_expires_at timestamptz NOT NULL,payload jsonb NOT NULL);
CREATE TABLE IF NOT EXISTS scheduled_contents(id text PRIMARY KEY,channel_id text NOT NULL,publish_at timestamptz NOT NULL,status text NOT NULL,version bigint NOT NULL,idempotency_key text NOT NULL UNIQUE,template_id text NOT NULL,template_version integer NOT NULL,payload jsonb NOT NULL,FOREIGN KEY(template_id,template_version) REFERENCES content_templates(id,version));
CREATE INDEX IF NOT EXISTS content_calendar_idx ON scheduled_contents(channel_id,publish_at,status);
CREATE TABLE IF NOT EXISTS export_tasks(id text PRIMARY KEY,status text NOT NULL,payload jsonb NOT NULL,created_at timestamptz NOT NULL);
CREATE TABLE IF NOT EXISTS audit_events(id text PRIMARY KEY,aggregate_id text NOT NULL,action text NOT NULL,payload jsonb NOT NULL,created_at timestamptz NOT NULL);
CREATE INDEX IF NOT EXISTS studio_audit_idx ON audit_events(aggregate_id,created_at);
