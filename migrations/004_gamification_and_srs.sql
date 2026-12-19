-- 004_gamification_and_srs.sql
-- Adds Gamification (XP, Streak, Pixel Avatar, Leaderboard) to user_settings
-- and Spaced Repetition (SRS / Weak Words) tracking to vocabularies.

ALTER TABLE public.user_settings
  ADD COLUMN IF NOT EXISTS display_name TEXT,
  ADD COLUMN IF NOT EXISTS avatar_id TEXT NOT NULL DEFAULT 'knight',
  ADD COLUMN IF NOT EXISTS show_on_leaderboard BOOLEAN NOT NULL DEFAULT TRUE,
  ADD COLUMN IF NOT EXISTS xp INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS current_streak INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS longest_streak INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS last_played_date DATE;

ALTER TABLE public.vocabularies
  ADD COLUMN IF NOT EXISTS correct_streak INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS wrong_count INTEGER NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS next_review_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS last_reviewed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_vocabularies_user_review
  ON public.vocabularies (user_id, next_review_at);

CREATE INDEX IF NOT EXISTS idx_game_sessions_played_at_user
  ON public.game_sessions (played_at DESC, user_id);
