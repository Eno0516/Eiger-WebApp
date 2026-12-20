-- 質問の表。
--
-- event_default_questions: サークルの標準の質問。イベントを作るとき、そのイベントの質問としてコピーされる。
-- event_questions: イベントの質問。標準の質問を後から変えても、作成済みのイベントの質問は変わらない。
--
-- event_questions.event_id には外部キーを張らない。イベントの作成時は、質問を先に保存してからイベントを保存するため
-- (途中で失敗しても、質問だけが残る向きにして、「質問のないイベント」ができないようにする)。
-- 残った質問は、どのイベントからも参照されない。

CREATE TABLE event_default_questions (
    circle_id text    NOT NULL,
    position  integer NOT NULL,
    label     text    NOT NULL,
    kind      text    NOT NULL,
    options   text[]  NOT NULL DEFAULT '{}',
    required  boolean NOT NULL DEFAULT false,
    PRIMARY KEY (circle_id, position)
);

CREATE TABLE event_questions (
    id       text    PRIMARY KEY,
    event_id text    NOT NULL,
    position integer NOT NULL,
    label    text    NOT NULL,
    kind     text    NOT NULL,
    options  text[]  NOT NULL DEFAULT '{}',
    required boolean NOT NULL DEFAULT false,
    UNIQUE (event_id, position)
);
