-- worker:edit-schema
-- Абонент без Telegram: почта, коды входа, связывание аккаунтов. Только добавляет, на таблицы других изменений не ссылается.

-- Почта абонента: нижний регистр, одна на аккаунт. NULL значит, что почты нет.
ALTER TABLE users ADD COLUMN email TEXT;
ALTER TABLE users ADD COLUMN email_verified_at INTEGER;
-- Письма кроме служебных: mail_off это отписка, notify_mail это выбор «слать и на почту, когда есть Telegram».
ALTER TABLE users ADD COLUMN mail_off INTEGER NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN notify_mail INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX users_email ON users (email) WHERE email IS NOT NULL;

-- Коды из писем: 6 цифр, срок и счётчик неверных попыток. Сам код в базе не лежит: он считается из соли и секретного
-- ключа сервера, поэтому по одной базе код не восстановить. purpose: login (вход) или link (почта привязывается
-- к аккаунту user_id).
CREATE TABLE email_codes (
    id         INTEGER PRIMARY KEY,
    purpose    TEXT    NOT NULL CHECK (purpose IN ('login', 'link')),
    email      TEXT    NOT NULL,
    user_id    INTEGER REFERENCES users (id),
    salt       BLOB    NOT NULL,
    attempts   INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    used_at    INTEGER
) STRICT;
CREATE INDEX email_codes_lookup ON email_codes (email, purpose, id);
CREATE INDEX email_codes_expires ON email_codes (expires_at);

-- Ссылки «привязать Telegram»: в базе хэш nonce, срок и когда использована.
CREATE TABLE tg_links (
    id         INTEGER PRIMARY KEY,
    nonce_hash BLOB    NOT NULL UNIQUE,
    user_id    INTEGER NOT NULL REFERENCES users (id),
    tg_id      INTEGER NOT NULL DEFAULT 0, -- кто открыл ссылку в боте; 0, пока никто
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    used_at    INTEGER
) STRICT;

-- Нижняя граница номеров абонентов. Влитый аккаунт удаляется, а SQLite отдаёт новой строке номер на единицу больше
-- наибольшего из оставшихся: без границы номер удалённого ушёл бы новому абоненту, а старые ссылки, письма и записи
-- указали бы на чужого человека. Новые абоненты получают номер выше и таблицы, и границы.
CREATE TABLE user_id_floor (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    floor INTEGER NOT NULL
) STRICT;

-- Журнал связываний: какой аккаунт что получил и какой пустой аккаунт влит (его номера в базе уже нет).
CREATE TABLE account_links (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users (id),
    kind        TEXT    NOT NULL CHECK (kind IN ('email', 'telegram')),
    absorbed_id INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL
) STRICT;
CREATE INDEX account_links_user ON account_links (user_id, id);

-- tg_id допускает NULL. Уникальность остаётся: в SQLite два NULL друг другу не равны, поэтому
-- уникальный индекс держит единственность только среди непустых. Правка схемы по рецепту из документации SQLite (без пересоздания
-- таблицы и без отключения проверки ссылок). Строку правит migrate.go: после неё он поднимает schema_version.
UPDATE sqlite_master SET sql = replace(sql, 'tg_id       INTEGER NOT NULL UNIQUE', 'tg_id       INTEGER UNIQUE') WHERE type = 'table' AND name = 'users';
