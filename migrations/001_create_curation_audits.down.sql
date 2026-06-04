-- Drop indexes
DROP INDEX IF EXISTS idx_curation_audits_content_embedding;
DROP INDEX IF EXISTS idx_curation_audits_prompt_version;
DROP INDEX IF EXISTS idx_curation_audits_miniflux_entry_id;
DROP INDEX IF EXISTS idx_curation_audits_recommendation;
DROP INDEX IF EXISTS idx_curation_audits_curated_at;

-- Drop table
DROP TABLE IF EXISTS curation_audits;

-- Drop extension (only if no other tables use it)
-- DROP EXTENSION IF EXISTS vector;