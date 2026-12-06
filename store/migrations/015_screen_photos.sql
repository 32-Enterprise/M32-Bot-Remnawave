-- Фото экранов бота: своё у экрана или общий баннер (screen = 'default'). Файл хранится, чтобы загрузить его
-- в Telegram заново, если file_id перестанет действовать после смены токена бота.
CREATE TABLE screen_photos (
    screen     TEXT PRIMARY KEY,
    data       BLOB NOT NULL,
    mime       TEXT NOT NULL,
    file_id    TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);
