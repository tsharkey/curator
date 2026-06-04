-- Remove model_name column and its index
DROP INDEX IF EXISTS idx_curation_audits_model_name;
ALTER TABLE curation_audits DROP COLUMN IF EXISTS model_name;