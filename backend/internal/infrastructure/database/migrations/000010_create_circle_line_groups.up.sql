-- サークルと、公式 LINE が入っている LINE グループの対応(イベントの告知を、そのグループに送るため)。
-- circles の sqlc 生成コードに手を入れないよう、別の表にしている。
-- 1 サークルに 1 グループ、1 グループは 1 サークルにだけ紐づく。
CREATE TABLE circle_line_groups (
    circle_id  UUID PRIMARY KEY REFERENCES circles (id) ON DELETE CASCADE,
    group_id   TEXT NOT NULL UNIQUE,
    linked_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
