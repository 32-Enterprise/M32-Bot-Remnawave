-- Ключи чтения: свой сервис владельца читает статистику и абонентов заголовком Authorization: Bearer.
-- Ключ показывается один раз при создании, здесь только его SHA-256. Строка появляется после «Да» владельца,
-- отключённый ключ остаётся строкой с disabled_at. Только добавляет таблицу.

-- ip: единственный адрес сервиса в обычной записи. seen_at: последний запрос по ключу, пишется не чаще раза в минуту.
CREATE TABLE read_keys (
    id          INTEGER PRIMARY KEY,
    token_hash  BLOB    NOT NULL UNIQUE,
    name        TEXT    NOT NULL,
    ip          TEXT    NOT NULL,
    created_at  INTEGER NOT NULL,
    seen_at     INTEGER,
    disabled_at INTEGER
) STRICT;
