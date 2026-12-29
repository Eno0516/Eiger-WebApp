-- 旧イベント機能(本体の events / event_participants)を削除する。
-- イベントはミニアプリ(miniapps/event。表は event_ の接頭辞)に移行済みで、本番にデータが無いため、データの移行はしない。
DROP TABLE IF EXISTS event_participants;
DROP TABLE IF EXISTS events;
