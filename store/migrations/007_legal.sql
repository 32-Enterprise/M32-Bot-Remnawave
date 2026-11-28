-- Согласие абонента с офертой и политикой: версия документов, с которой он согласился, и когда.
-- Пустая версия значит, что согласия ещё нет. Только добавляет колонки.
ALTER TABLE users ADD COLUMN legal_version TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN legal_at INTEGER;
