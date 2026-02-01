CREATE TABLE IF NOT EXISTS sync_task_s3_details (
    id UUID PRIMARY KEY,
    task_id UUID NOT NULL,
    source_bucket TEXT NOT NULL,
    destination_bucket TEXT NOT NULL,
    files TEXT [],

    UNIQUE(task_id),
    FOREIGN KEY (task_id) REFERENCES sync_tasks(id) ON DELETE CASCADE
);

CREATE INDEX idx_sync_task_s3_details_task_id ON sync_task_s3_details (task_id);

INSERT INTO sync_task_s3_details (id, task_id, source_bucket, destination_bucket, files) VALUES
    ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', 'src-bucket', 'dst-bucket', ARRAY['file1.txt', 'file2.txt', 'file3.txt']);
