ALTER TABLE crawl_jobs ADD COLUMN agent_readiness_score_overall REAL NOT NULL DEFAULT 0;
ALTER TABLE crawl_jobs ADD COLUMN agent_readiness_score_data TEXT NOT NULL DEFAULT '{}';
