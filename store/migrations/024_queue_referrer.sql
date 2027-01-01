-- Порядок очереди, индексы очереди и приглашённых. Добавляет столбец и индексы, индекс outbox_due пересобирает.

-- «Друзья» считают друзей абонента и их покупки: без индекса запрос обходил всех абонентов и весь журнал денег.
CREATE INDEX users_referrer ON users (referrer_id) WHERE referrer_id IS NOT NULL;

-- Зависшие задачи ищутся на каждом проходе очереди, раз в секунду: индекс держит только невыполненные.
CREATE INDEX outbox_open ON outbox (created_at) WHERE done_at IS NULL;

-- bulk: 1 у массовой синхронизации (правка лимитов тарифа, сверка), она ждёт, пока пройдут все остальные задачи.
ALTER TABLE outbox ADD COLUMN bulk INTEGER NOT NULL DEFAULT 0 CHECK (bulk IN (0, 1));
DROP INDEX outbox_due;
CREATE INDEX outbox_due ON outbox (bulk, next_at) WHERE done_at IS NULL;
