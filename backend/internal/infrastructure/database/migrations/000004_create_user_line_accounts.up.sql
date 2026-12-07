CREATE TABLE user_line_accounts (
  user_id   UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  line_id   VARCHAR(255) NOT NULL,
  linked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
