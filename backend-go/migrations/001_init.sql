CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS jobs (
    id BIGSERIAL PRIMARY KEY,
    encrypt_job_id TEXT NOT NULL UNIQUE,
    security_id TEXT NOT NULL,
    lid TEXT NOT NULL,

    job_name TEXT,
    salary_desc TEXT,
    city_name TEXT,
    area_district TEXT,
    brand_name TEXT,
    brand_scale_name TEXT,
    brand_industry TEXT,
    experience_name TEXT,
    degree_name TEXT,
    labels TEXT[],
    boss_name TEXT,
    boss_title TEXT,
    active_time_desc TEXT,
    post_description TEXT,
    address TEXT,

    embedding vector(1536),

    crawled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    source TEXT NOT NULL DEFAULT 'boss-helper',
    raw_payload JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jobs_city_name ON jobs(city_name);
CREATE INDEX IF NOT EXISTS idx_jobs_brand_name ON jobs(brand_name);
CREATE INDEX IF NOT EXISTS idx_jobs_job_name_trgm ON jobs USING GIN (to_tsvector('simple', coalesce(job_name,'')));
CREATE INDEX IF NOT EXISTS idx_jobs_post_desc_trgm ON jobs USING GIN (to_tsvector('simple', coalesce(post_description,'')));
CREATE INDEX IF NOT EXISTS idx_jobs_embedding ON jobs USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
