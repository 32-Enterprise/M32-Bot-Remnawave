-- Заявки на вывод денег, заработанных на друзьях (ref.withdraw). Только добавляет таблицу и индексы.

-- amount: копейки, на время заявки списаны с баланса строкой истории withdraw. details: реквизиты абонента,
-- личные данные. status: open ждёт решения, paid выплачено вне бота, rejected отказано (деньги вернулись строкой
-- withdraw_back), canceled отменена абонентом (тоже вернулись). reason: причина отказа. admin_tg_id: кто решил,
-- 0 у открытой и отменённой абонентом. decided_at: когда закрыта.
CREATE TABLE withdrawals (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users (id),
    amount      INTEGER NOT NULL CHECK (amount > 0),
    details     TEXT    NOT NULL,
    status      TEXT    NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'paid', 'rejected', 'canceled')),
    reason      TEXT    NOT NULL DEFAULT '',
    admin_tg_id INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL,
    decided_at  INTEGER
) STRICT;
CREATE INDEX withdrawals_user ON withdrawals (user_id, id);
-- Открытая заявка у абонента одна: вторая одновременная не проходит
CREATE UNIQUE INDEX withdrawals_open ON withdrawals (user_id) WHERE status = 'open';
-- Список админки с фильтром по статусу
CREATE INDEX withdrawals_status ON withdrawals (status, id);
