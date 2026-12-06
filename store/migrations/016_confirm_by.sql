-- Автор заявки «Да»: админка показывает каждому админу его заявки и их срок. Только добавляет столбец и индекс.

-- by_tg_id: Telegram ID админа, который попросил действие. 0 у входа и у заявок до этой миграции.
ALTER TABLE confirms ADD COLUMN by_tg_id INTEGER NOT NULL DEFAULT 0;
CREATE INDEX confirms_by ON confirms (by_tg_id, created_at);
