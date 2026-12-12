-- 学年を整数（1〜4）から選択式の文字列（B1〜B4 / M1 / M2 / D / OB / OG）に変える。
-- 既存の 1〜4 は B1〜B4 に変換し、それ以外は NULL にする。
ALTER TABLE user_profiles
  ALTER COLUMN grade TYPE VARCHAR(2)
  USING (CASE WHEN grade BETWEEN 1 AND 4 THEN 'B' || grade::text END);

ALTER TABLE user_profiles
  ADD CONSTRAINT user_profiles_grade_check
  CHECK (grade IN ('B1','B2','B3','B4','M1','M2','D','OB','OG'));
