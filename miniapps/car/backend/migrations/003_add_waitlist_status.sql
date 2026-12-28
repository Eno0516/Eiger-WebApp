-- キャンセル待ちの状態。申請した本人が取り下げられるようにする(行は消さず、状態を変える)。
ALTER TABLE car_waitlist_entries
    ADD COLUMN status text NOT NULL DEFAULT 'waiting',
    ADD CONSTRAINT car_waitlist_entries_status_valid CHECK (status IN ('waiting', 'withdrawn'));

-- メンバーの「自分のキャンセル待ち」を引くための索引。
CREATE INDEX car_waitlist_entries_member_idx ON car_waitlist_entries (circle_id, member_id, start_at);
