-- Migration: 007_create_stories.sql
-- Description: Create stories table for English-Thai interactive reading stories (no RLS)

CREATE TABLE IF NOT EXISTS stories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    title_th TEXT NOT NULL,
    summary TEXT NOT NULL,
    summary_th TEXT NOT NULL,
    content TEXT NOT NULL,
    content_th TEXT NOT NULL,
    level TEXT NOT NULL DEFAULT 'A2',
    category TEXT NOT NULL DEFAULT 'daily-life',
    reading_time_minutes INT NOT NULL DEFAULT 3,
    vocab_highlights JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_published BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stories_published_created
    ON stories (is_published, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_stories_category
    ON stories (category);
