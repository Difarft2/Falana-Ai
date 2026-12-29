-- Migration 3 down: remove Phase 2-7 platform schema.
DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS background_task_events;
DROP TABLE IF EXISTS background_tasks;
DROP TABLE IF EXISTS proactive_triggers;
DROP TABLE IF EXISTS companion_state;
DROP TABLE IF EXISTS behavior_profiles;
DROP TABLE IF EXISTS memory_relations;
DROP TABLE IF EXISTS memory_revisions;
DROP TABLE IF EXISTS memories;
DROP INDEX IF EXISTS idx_ai_task_attempts_task;
DROP TABLE IF EXISTS ai_task_attempts;
DROP TABLE IF EXISTS ai_tasks;
DROP TABLE IF EXISTS provider_configs;
DROP INDEX IF EXISTS idx_messages_conversation_created;
ALTER TABLE messages DROP COLUMN IF EXISTS parent_message_id;
ALTER TABLE messages DROP COLUMN IF EXISTS metadata;
DROP INDEX IF EXISTS idx_conversations_updated_at;
ALTER TABLE conversations DROP COLUMN IF EXISTS status;
DROP INDEX IF EXISTS idx_owner_sessions_expires_at;
DROP TABLE IF EXISTS owner_sessions;
ALTER TABLE owner_credentials
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS expires_at,
    DROP COLUMN IF EXISTS lock_until,
    DROP COLUMN IF EXISTS failures,
    DROP COLUMN IF EXISTS max_failures;
