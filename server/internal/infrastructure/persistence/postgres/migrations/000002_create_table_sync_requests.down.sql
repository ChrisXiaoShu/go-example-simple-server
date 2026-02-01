DELETE FROM sync_requests WHERE id = '00000000-0000-0000-0000-000000000001';

DROP TRIGGER IF EXISTS update_updated_at ON sync_requests;

DROP INDEX IF EXISTS idx_sync_requests_app_id;

DROP TABLE IF EXISTS sync_requests;
