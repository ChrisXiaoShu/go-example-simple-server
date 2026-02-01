CREATE TABLE IF NOT EXISTS sync_task_data_details (
    id UUID PRIMARY KEY,
    task_id UUID NOT NULL,
    version SMALLINT NOT NULL,
    event_topic TEXT NOT NULL,
    filepath TEXT NOT NULL,

    UNIQUE(task_id),
    FOREIGN KEY (task_id) REFERENCES sync_tasks(id) ON DELETE CASCADE
);

CREATE INDEX idx_sync_task_data_details_task_id ON sync_task_data_details (task_id);

INSERT INTO sync_task_data_details (id, task_id, version, event_topic, filepath) VALUES
    ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002', 1, 'event-topic', 'filepath');
