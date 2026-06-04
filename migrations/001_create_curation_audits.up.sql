-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Create curation_audits table
CREATE TABLE curation_audits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_url TEXT NOT NULL,
    recommendation TEXT NOT NULL CHECK (recommendation IN ('read', 'maybe', 'skip')),
    reasoning TEXT NOT NULL,
    curated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    prompt_version TEXT NOT NULL,
    miniflux_entry_id BIGINT,
    article_title TEXT,
    article_content TEXT,
    content_embedding vector(1536), -- OpenAI embedding dimension, can be adjusted later
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for common queries
CREATE INDEX idx_curation_audits_curated_at ON curation_audits(curated_at);
CREATE INDEX idx_curation_audits_recommendation ON curation_audits(recommendation);
CREATE INDEX idx_curation_audits_miniflux_entry_id ON curation_audits(miniflux_entry_id);
CREATE INDEX idx_curation_audits_prompt_version ON curation_audits(prompt_version);

-- Create index for vector similarity search (using cosine distance)
CREATE INDEX idx_curation_audits_content_embedding ON curation_audits 
USING ivfflat (content_embedding vector_cosine_ops) WITH (lists = 100);