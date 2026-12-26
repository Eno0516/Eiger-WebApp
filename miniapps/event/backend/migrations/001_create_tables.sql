-- イベントミニアプリの表。本体の表と区別するため、すべて event_ の接頭辞を付ける。
--
-- circle_id / user_id は本体が管理する識別子のため、型は文字列として扱い、外部キーは張らない。
-- 本体の旧 events / event_participants(本体のマイグレーション 000006・000007)と名前がぶつからないよう、参加申込の表は event_applications とする(旧表は、ミニアプリへの移行が済んでから本体側で削除する)。

CREATE TABLE event_events (
    id           text PRIMARY KEY,
    circle_id    text        NOT NULL,
    title        text        NOT NULL,
    date         date        NOT NULL,
    description  text        NOT NULL DEFAULT '',
    -- 参加可になった人にだけ見せる案内(集合場所・持ち物など)。イベント全体で共通の自由記述。
    participant_notes text NOT NULL DEFAULT '',
    -- 参加可になった人にだけ見せる LINE グループの URL。無いイベントもあるので NULL を許す。
    line_group_url text,
    confirmed_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX event_events_circle_id_idx ON event_events (circle_id);

CREATE TABLE event_applications (
    event_id   text        NOT NULL REFERENCES event_events (id) ON DELETE CASCADE,
    user_id    text        NOT NULL,
    status     text        NOT NULL DEFAULT 'pending',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, user_id)
);
