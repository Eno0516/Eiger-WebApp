-- 車の予約ミニアプリの表。本体の表と区別するため、すべて car_ の接頭辞を付ける。
--
-- circle_id / member_id は本体が管理する識別子のため、型は文字列として扱い、外部キーは張らない。
-- car_id の存在確認は usecase が行う(予約・申告のたびに車を取得する)ため、外部キーは張らない。

-- 重複予約を DB でも防ぐ排他制約(等価比較と範囲の重なりを組み合わせる)に必要。
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE car_cars (
    id           text PRIMARY KEY,
    circle_id    text    NOT NULL,
    name         text    NOT NULL,
    plate_number text    NOT NULL DEFAULT '',
    available    boolean NOT NULL DEFAULT true
);

CREATE INDEX car_cars_circle_id_idx ON car_cars (circle_id);

CREATE TABLE car_reservations (
    id          text PRIMARY KEY,
    car_id      text        NOT NULL,
    circle_id   text        NOT NULL,
    member_id   text        NOT NULL,
    start_at    timestamptz NOT NULL,
    end_at      timestamptz NOT NULL,
    status      text        NOT NULL,
    distance_km integer     NOT NULL DEFAULT 0,
    return_note text        NOT NULL DEFAULT '',
    returned_at timestamptz,

    CONSTRAINT car_reservations_status_valid   CHECK (status IN ('reserved', 'in_use', 'returned', 'cancelled')),
    CONSTRAINT car_reservations_period_valid   CHECK (end_at > start_at),
    CONSTRAINT car_reservations_distance_valid CHECK (distance_km >= 0),

    -- 同じ車の、予約済み・利用中の時間帯は重ならない([開始, 終了) の半開区間)。
    -- キャンセル済み・返却済みの予約は、時間帯を押さえない。
    -- usecase の事前チェックをすり抜けた同時予約も、ここで必ず防ぐ。
    CONSTRAINT car_reservations_no_overlap EXCLUDE USING gist (
        car_id WITH =,
        tstzrange(start_at, end_at, '[)') WITH &&
    ) WHERE (status IN ('reserved', 'in_use'))
);

CREATE INDEX car_reservations_circle_start_idx ON car_reservations (circle_id, start_at);
CREATE INDEX car_reservations_member_idx       ON car_reservations (circle_id, member_id, start_at);

CREATE TABLE car_location_reports (
    id             bigserial PRIMARY KEY,
    car_id         text        NOT NULL,
    circle_id      text        NOT NULL,
    reservation_id text        NOT NULL,
    member_id      text        NOT NULL,
    link           text        NOT NULL,
    note           text        NOT NULL DEFAULT '',
    reported_at    timestamptz NOT NULL,

    CONSTRAINT car_location_reports_link_present CHECK (link <> '')
);

-- 車ごとの最新の申告を引くための索引。
CREATE INDEX car_location_reports_latest_idx ON car_location_reports (car_id, reported_at DESC, id DESC);
