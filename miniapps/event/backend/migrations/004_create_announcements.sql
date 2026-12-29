-- LINE グループへの告知の予約。指定した日時に、イベントの告知(タイトル・日付・イベントページの URL)を送る。
--
-- status: scheduled(送信待ち) / sent(送信済み) / cancelled(取り消し済み)。
-- 文面は送信時に、そのときのイベントの内容から作る(予約には持たない)。
-- 送信済み・取り消し済みの予約は、変更も取り消しもできない(repository が、状態の確認と更新を 1 文で行う)。
CREATE TABLE event_announcements (
    id           text PRIMARY KEY,
    event_id     text        NOT NULL REFERENCES event_events (id) ON DELETE CASCADE,
    scheduled_at timestamptz NOT NULL,
    status       text        NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'cancelled')),
    sent_at      timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX event_announcements_event_id_idx ON event_announcements (event_id);
-- 送信時刻になった、送信待ちの予約を探すための索引。
CREATE INDEX event_announcements_due_idx ON event_announcements (scheduled_at) WHERE status = 'scheduled';
