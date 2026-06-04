-- Add index on article_url for efficient URL deduplication
CREATE INDEX idx_curation_audits_article_url ON curation_audits(article_url);