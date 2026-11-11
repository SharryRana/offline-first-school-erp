DELETE FROM permissions WHERE code IN ('sync.push', 'sync.pull', 'sync.conflicts.view', 'sync.conflicts.manage');
DROP TABLE IF EXISTS sync_conflicts;
DROP TABLE IF EXISTS sync_change_feed;
DROP TABLE IF EXISTS sync_outbox_events;
