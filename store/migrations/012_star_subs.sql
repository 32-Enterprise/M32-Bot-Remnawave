-- Автоподписки Stars: номер первого списания нужен, чтобы отменить подписку в Telegram. Только добавляет таблицу.

-- Одна строка на абонента и тариф. charge_id это номер первого списания подписки. canceled_at 0: подписка идёт.
-- Без внешнего ключа на тариф: тариф могут удалить, а отменить подписку всё равно нужно.
CREATE TABLE star_subs (
    user_id     INTEGER NOT NULL REFERENCES users (id),
    tariff_id   INTEGER NOT NULL,
    charge_id   TEXT    NOT NULL,
    created_at  INTEGER NOT NULL,
    canceled_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, tariff_id)
) STRICT;
