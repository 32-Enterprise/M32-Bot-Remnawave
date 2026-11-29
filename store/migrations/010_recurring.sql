-- Автоплатёж: согласия, ожидающие согласия при оплате и попытки списания. Только добавляет таблицы.

-- Согласие абонента на списание. Способ оплаты это ссылка кассы, зашифрованная тем же ключом, что секреты настроек.
-- terms это текст условий, который абонент видел до оплаты. На абонента одно живое (active или paused) согласие.
CREATE TABLE recurring (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id),
    gateway    TEXT    NOT NULL,
    method_enc TEXT    NOT NULL DEFAULT '',
    tariff_id  INTEGER NOT NULL REFERENCES tariffs (id),
    days       INTEGER NOT NULL CHECK (days > 0),
    amount     INTEGER NOT NULL CHECK (amount > 0),
    terms      TEXT    NOT NULL,
    status     TEXT    NOT NULL CHECK (status IN ('active', 'paused', 'revoked')),
    why        TEXT    NOT NULL DEFAULT '', -- почему приостановлено: price, tariff, fails
    fails      INTEGER NOT NULL DEFAULT 0,
    next_at    INTEGER NOT NULL DEFAULT 0, -- когда можно пробовать списание снова
    created_at INTEGER NOT NULL,
    paused_at  INTEGER NOT NULL DEFAULT 0,
    revoked_at INTEGER NOT NULL DEFAULT 0,
    scheduled  INTEGER NOT NULL DEFAULT 0, -- подписка на стороне кассы: она сама списывает раз в период
    ref_hash   TEXT    NOT NULL DEFAULT ''  -- хэш номера подписки кассы: по нему находится согласие при списании кассы
) STRICT;
CREATE INDEX recurring_ref ON recurring (gateway, ref_hash) WHERE ref_hash <> '';
CREATE UNIQUE INDEX recurring_live ON recurring (user_id) WHERE status <> 'revoked';

-- Согласие, данное при оплате: становится согласием, когда касса подтвердила платёж и вернула способ оплаты.
CREATE TABLE recurring_offers (
    payment_id INTEGER PRIMARY KEY REFERENCES payments (id),
    user_id    INTEGER NOT NULL REFERENCES users (id),
    tariff_id  INTEGER NOT NULL REFERENCES tariffs (id),
    days       INTEGER NOT NULL CHECK (days > 0),
    amount     INTEGER NOT NULL CHECK (amount > 0),
    terms      TEXT    NOT NULL,
    trial      INTEGER NOT NULL DEFAULT 0, -- оплачен пробный период: тариф начнётся после него
    created_at INTEGER NOT NULL
) STRICT;

-- Попытка списания за период: period это дата окончания подписки, которую продлеваем, n номер попытки.
CREATE TABLE recurring_attempts (
    id           INTEGER PRIMARY KEY,
    recurring_id INTEGER NOT NULL REFERENCES recurring (id),
    period       INTEGER NOT NULL,
    n            INTEGER NOT NULL CHECK (n > 0),
    payment_id   INTEGER NOT NULL DEFAULT 0,
    status       TEXT    NOT NULL CHECK (status IN ('pending', 'paid', 'failed')),
    renewed      INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL,
    UNIQUE (recurring_id, period, n)
) STRICT;
CREATE INDEX recurring_attempts_payment ON recurring_attempts (payment_id) WHERE payment_id <> 0;

-- Платный пробный период: тариф, который включится после него (пусто у обычного).
ALTER TABLE subscriptions ADD COLUMN after_tariff_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE subscriptions ADD COLUMN after_days INTEGER NOT NULL DEFAULT 0;

-- Умная корзина может хранить покупку платного пробного периода: tariff_id и days тогда тариф после него.
ALTER TABLE pending_buys ADD COLUMN trial INTEGER NOT NULL DEFAULT 0;
