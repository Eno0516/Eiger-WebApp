-- 参加申込に、質問への回答を持たせる。状態は applied(申込中) / confirmed(参加可) / rejected(見送り)。
--
-- answers: 質問の ID → 回答の配列(自由入力・単一選択は 1 件、複数選択は複数件)。
-- 質問の ID は event_questions.id だが、質問は置き換えで ID が変わりうるため外部キーは張らない
-- (申込が入った後は質問を変更できない、という規則を usecase 側で守る)。
ALTER TABLE event_participants ADD COLUMN answers jsonb NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE event_participants ALTER COLUMN status SET DEFAULT 'applied';
