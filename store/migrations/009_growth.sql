-- Рост: подарки и рекламные кампании. Только добавляет, на таблицы других изменений не ссылается.

-- Подарочные подписки. В базе только хэш кода: по базе ссылку подарка не восстановить.
-- Цена и срок заморожены на момент покупки.
CREATE TABLE gifts (
    id          INTEGER PRIMARY KEY,
    buyer_id    INTEGER NOT NULL REFERENCES users (id),
    tariff_id   INTEGER NOT NULL REFERENCES tariffs (id),
    days        INTEGER NOT NULL CHECK (days > 0),
    price       INTEGER NOT NULL CHECK (price >= 0),
    code_hash   BLOB    NOT NULL UNIQUE,
    req_key     TEXT    NOT NULL DEFAULT '', -- ключ повтора покупки: по нему и секрету сервера код восстанавливается для показа
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL,
    claimed_by  INTEGER REFERENCES users (id),
    claimed_at  INTEGER,
    refunded_at INTEGER,
    CHECK (claimed_by IS NULL OR refunded_at IS NULL) -- забран или возвращён, но не оба сразу
) STRICT;
CREATE INDEX gifts_buyer ON gifts (buyer_id, id);
-- Возврат незабранных идёт по сроку
CREATE INDEX gifts_open ON gifts (expires_at) WHERE claimed_by IS NULL AND refunded_at IS NULL;

-- Рекламные кампании: ссылка t.me/<бот>?start=c_<код>
CREATE TABLE campaigns (
    id              INTEGER PRIMARY KEY,
    code            TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    name            TEXT    NOT NULL,
    partner_percent INTEGER NOT NULL DEFAULT 0 CHECK (partner_percent BETWEEN 0 AND 100),
    active          INTEGER NOT NULL DEFAULT 1,
    created_at      INTEGER NOT NULL
) STRICT;

-- За какой кампанией закреплён абонент. Ставится один раз, при первом входе.
ALTER TABLE users ADD COLUMN campaign_id INTEGER REFERENCES campaigns (id);
CREATE INDEX users_campaign ON users (campaign_id, created_at) WHERE campaign_id IS NOT NULL;

-- Запуски по ссылке кампании, свёрнутые по дням. Остальные цифры кампании считаются запросом по периоду.
CREATE TABLE campaign_hits (
    campaign_id INTEGER NOT NULL REFERENCES campaigns (id),
    day         INTEGER NOT NULL, -- номер дня: (unix + сдвиг пояса сводки) / 86400
    hits        INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (campaign_id, day)
) STRICT;

-- Ждущая смена тарифа пришла подарком: её нельзя отменить, next_price это цена подарка. Докупленные устройства при
-- подарке того же тарифа заканчиваются в extra_devices_until: подаренные дни за них не оплачены.
ALTER TABLE subscriptions ADD COLUMN next_gift INTEGER NOT NULL DEFAULT 0;
ALTER TABLE subscriptions ADD COLUMN extra_devices_until INTEGER NOT NULL DEFAULT 0;
