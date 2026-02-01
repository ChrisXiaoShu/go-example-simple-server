DELETE FROM sync_task_data_details WHERE id = '00000000-0000-0000-0000-000000000001';

DROP INDEX IF EXISTS idx_sync_task_data_details_task_id;

DROP TABLE IF EXISTS sync_task_data_details;
