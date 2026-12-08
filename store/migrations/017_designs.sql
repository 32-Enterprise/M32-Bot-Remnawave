-- Архивы своего дизайна Mini App (вид «Свой»). Архив zip хранится как загружен: бэкап и переезд базы забирают его,
-- распакованные файлы сервер держит в памяти. Включает архив настройка app.design_sha.

-- sha: sha256 архива в hex, по нему адрес /design/<sha>/. size: байт архива, files: файлов после проверки,
-- unpacked: байт распакованного. by_tg_id: кто загрузил.
CREATE TABLE designs (
    sha        TEXT PRIMARY KEY,
    data       BLOB NOT NULL,
    size       INTEGER NOT NULL,
    files      INTEGER NOT NULL,
    unpacked   INTEGER NOT NULL,
    by_tg_id   INTEGER NOT NULL,
    created_at INTEGER NOT NULL
);
CREATE INDEX designs_created ON designs (created_at);
