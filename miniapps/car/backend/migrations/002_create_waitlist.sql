-- キャンセル待ち。すでに予約が入っている時間帯に、別のメンバーが申請する。
-- 予約と違い、同じ時間帯に複数の申請が並んでよいため、排他制約は張らない。
CREATE TABLE car_waitlist_entries (
    id         text PRIMARY KEY,
    car_id     text        NOT NULL,
    circle_id  text        NOT NULL,
    member_id  text        NOT NULL,
    start_at   timestamptz NOT NULL,
    end_at     timestamptz NOT NULL,
    created_at timestamptz NOT NULL,

    CONSTRAINT car_waitlist_entries_period_valid CHECK (end_at > start_at)
);

CREATE INDEX car_waitlist_entries_car_start_idx ON car_waitlist_entries (car_id, start_at);
