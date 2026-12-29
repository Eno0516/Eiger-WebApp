-- 旧イベント機能の表を、000006・000007 と同じ定義で作り直す(消えたデータは戻らない)。
CREATE TABLE IF NOT EXISTS events (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  circle_id      UUID NOT NULL REFERENCES circles(id) ON DELETE CASCADE,
  title          VARCHAR(255) NOT NULL,
  date           DATE NOT NULL,
  description    TEXT NOT NULL DEFAULT '',
  form_id        UUID,
  liff_url       TEXT NOT NULL DEFAULT '',
  line_group_url TEXT NOT NULL DEFAULT '',
  confirmed_at   TIMESTAMPTZ,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS event_participants (
  event_id   UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  status     VARCHAR(50) NOT NULL DEFAULT 'pending',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (event_id, user_id)
);
