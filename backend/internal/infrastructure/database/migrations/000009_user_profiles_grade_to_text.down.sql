ALTER TABLE user_profiles DROP CONSTRAINT user_profiles_grade_check;

-- B1〜B4 は 1〜4 に戻す。M・D・OB・OG は整数で表せないので NULL にする。
ALTER TABLE user_profiles
  ALTER COLUMN grade TYPE SMALLINT
  USING (CASE WHEN grade IN ('B1','B2','B3','B4') THEN substr(grade, 2)::smallint END);
