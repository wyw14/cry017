CREATE INDEX IF NOT EXISTS idx_polls_organization_status ON polls(organization_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_polls_creator ON polls(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_polls_tags ON polls USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_poll_time ON comments(poll_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_organization_time ON audit_events(organization_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
