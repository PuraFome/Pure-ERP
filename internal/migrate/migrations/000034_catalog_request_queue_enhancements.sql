ALTER TABLE catalog_requests
  ADD COLUMN internal_note STRING NULL CHECK (internal_note IS NULL OR length(internal_note) <= 1000);

ALTER TABLE catalog_requests DROP CONSTRAINT check_status;
ALTER TABLE catalog_requests ADD CONSTRAINT check_status
  CHECK (status IN ('new', 'in_progress', 'closed', 'canceled', 'no_forecast'));

ALTER TABLE catalog_requests DROP CONSTRAINT check_status_closed_at;
ALTER TABLE catalog_requests ADD CONSTRAINT check_status_closed_at
  CHECK ((status IN ('closed', 'canceled', 'no_forecast')) = (closed_at IS NOT NULL));

ALTER TABLE catalog_requests DROP CONSTRAINT check_status_retention_until;
ALTER TABLE catalog_requests ADD CONSTRAINT check_status_retention_until
  CHECK (status NOT IN ('closed', 'canceled', 'no_forecast') OR retention_until IS NOT NULL);
