-- 告知の送信(スケジューラ)のための列。
--
-- attempts: 送信を試みた回数(失敗を含む)。決められた回数に達したら、status を failed にしてあきらめる。
-- next_attempt_at: これより前は、他の実行が確保しない時刻(確保中のリース兼、再試行の待ち)。NULL なら、すぐ確保できる。
-- last_error: 直近の失敗の理由(運用で調べる用)。
ALTER TABLE event_announcements ADD COLUMN attempts int NOT NULL DEFAULT 0;
ALTER TABLE event_announcements ADD COLUMN next_attempt_at timestamptz;
ALTER TABLE event_announcements ADD COLUMN last_error text NOT NULL DEFAULT '';
ALTER TABLE event_announcements DROP CONSTRAINT event_announcements_status_check;
ALTER TABLE event_announcements ADD CONSTRAINT event_announcements_status_check CHECK (status IN ('scheduled', 'sent', 'cancelled', 'failed'));
