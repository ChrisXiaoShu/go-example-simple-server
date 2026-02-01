CREATE TABLE IF NOT EXISTS sync_tasks (
  id UUID PRIMARY KEY,
  request_id UUID NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP NULL,
  status SMALLINT NOT NULL,
  type SMALLINT NOT NULL,
  sequence SMALLINT NOT NULL,

  UNIQUE(request_id, sequence),
  FOREIGN KEY (request_id) REFERENCES sync_requests(id) ON DELETE CASCADE
);

CREATE INDEX idx_sync_tasks_request_id ON sync_tasks (request_id);

CREATE TRIGGER update_updated_at
BEFORE UPDATE ON sync_tasks
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

INSERT INTO sync_tasks (id, request_id, status, type, sequence) VALUES
    ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', 1, 1, 1),
    ('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001', 1, 4, 2);
