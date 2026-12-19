-- 005_add_cefr_level.sql
-- Adds CEFR difficulty level (A1, A2, B1, B2, C1, C2) to public_word_bank and vocabularies.

ALTER TABLE public.public_word_bank
  ADD COLUMN IF NOT EXISTS cefr_level TEXT;

ALTER TABLE public.vocabularies
  ADD COLUMN IF NOT EXISTS cefr_level TEXT;

CREATE INDEX IF NOT EXISTS idx_public_word_bank_category_cefr
  ON public.public_word_bank (category, cefr_level);
