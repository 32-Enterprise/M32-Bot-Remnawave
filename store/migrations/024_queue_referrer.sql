-- Индексы очереди и приглашённых. Только добавляет индексы.

-- «Друзья» считают друзей абонента и их покупки: без индекса запрос обходил всех абонентов и весь журнал денег.
CREATE INDEX users_referrer ON users (referrer_id) WHERE referrer_id IS NOT NULL;

-- Зависшие задачи ищутся на каждом проходе очереди, раз в секунду: индекс держит только невыполненные.
CREATE INDEX outbox_open ON outbox (created_at) WHERE done_at IS NULL;
