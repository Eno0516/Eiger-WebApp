-- circles に、参加申込フォームの URL を持たせる。
-- 000002 の作成時に抜けていたが、リポジトリ（sqlc のクエリ）と API は、このカラムを前提にしている。
ALTER TABLE circles ADD COLUMN application_form_url TEXT NOT NULL DEFAULT '';
