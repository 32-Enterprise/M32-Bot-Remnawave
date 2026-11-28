-- Удержание: мягкий доступ после окончания подписки и имена устройств. Только добавляет.

-- Мягкий доступ: до какого момента он идёт (0, если не идёт) и когда закончился последний.
ALTER TABLE subscriptions ADD COLUMN grace_until INTEGER NOT NULL DEFAULT 0;
ALTER TABLE subscriptions ADD COLUMN grace_ended_at INTEGER NOT NULL DEFAULT 0;
-- Сквады абонента в панели на входе в мягкий доступ (JSON) и признак, что снимок снят: после мягкого доступа они возвращаются.
ALTER TABLE subscriptions ADD COLUMN grace_squads TEXT NOT NULL DEFAULT '[]';
ALTER TABLE subscriptions ADD COLUMN grace_squads_kept INTEGER NOT NULL DEFAULT 0;
CREATE INDEX subscriptions_grace ON subscriptions (grace_until) WHERE grace_until > 0;

-- Свои имена устройств. Само устройство живёт в панели, здесь только имя по HWID.
CREATE TABLE device_names (
    user_id    INTEGER NOT NULL REFERENCES users (id),
    hwid       TEXT    NOT NULL,
    name       TEXT    NOT NULL,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, hwid)
) STRICT;

-- Своя иконка кабинета для экрана «Домой» телефона: одна строка, PNG до 64 КБ. Нет строки: иконка по умолчанию.
CREATE TABLE app_icon (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    png        BLOB    NOT NULL,
    updated_at INTEGER NOT NULL
) STRICT;
