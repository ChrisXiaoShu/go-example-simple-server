CREATE TABLE IF NOT EXISTS sync_requests (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP NULL,
    app_id TEXT NOT NULL,
    hash BYTEA NOT NULL,

    UNIQUE(hash)
);

CREATE INDEX idx_sync_requests_app_id ON sync_requests (app_id);

CREATE TRIGGER update_updated_at
BEFORE UPDATE ON sync_requests
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

INSERT INTO sync_requests (id, app_id, hash) VALUES ('00000000-0000-0000-0000-000000000001', 'backend-dev', sha256('migration-hash'::BYTEA));
