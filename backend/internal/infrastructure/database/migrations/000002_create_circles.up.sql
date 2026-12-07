CREATE TABLE circles (
  id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name                 VARCHAR(255) NOT NULL,
  description          TEXT NOT NULL DEFAULT '',
  spreadsheet_id       VARCHAR(255) NOT NULL DEFAULT '',
  uuid_column          VARCHAR(10) NOT NULL DEFAULT 'A',
  created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
