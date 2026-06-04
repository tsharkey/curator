-- Add model_name column to curation_audits table
ALTER TABLE curation_audits ADD COLUMN model_name TEXT NOT NULL DEFAULT 'unknown';

-- Create index for model name queries
CREATE INDEX idx_curation_audits_model_name ON curation_audits(model_name);