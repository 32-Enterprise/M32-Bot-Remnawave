-- Индекс приглашённых. Только добавляет индекс.

-- «Друзья» считают друзей абонента и их покупки: без индекса запрос обходил всех абонентов и весь журнал денег.
CREATE INDEX users_referrer ON users (referrer_id) WHERE referrer_id IS NOT NULL;
