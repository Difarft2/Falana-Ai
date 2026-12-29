-- Migration 4: Enforce one active/pending memory per normalized content.
-- Soft-deleted and archived memories are excluded so content can be forgotten
-- and later re-created without losing revision history.
CREATE UNIQUE INDEX IF NOT EXISTS idx_memories_active_pending_content_unique
    ON memories (lower(btrim(content)))
    WHERE status IN ('active', 'pending');
