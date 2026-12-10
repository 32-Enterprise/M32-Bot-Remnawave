-- Доли бонусов за друга по платежам друга: возврат платежа друга снимает с пригласившего бонус за этот платёж.
-- Только добавляет таблицу и индекс.

-- ledger_id: строка бонуса пригласившему (ref_buy или ref_gift), по ней видно, кому начислено. payment_id: оплаченный
-- платёж друга, деньги которого пошли в покупку. bonus: доля бонуса за этот платёж, копейки. Платёж стал
-- возвращённым: доля снята, «заработано на друзьях» меньше на неё.
CREATE TABLE ref_bonus_pays (
    ledger_id  INTEGER NOT NULL REFERENCES ledger (id),
    payment_id INTEGER NOT NULL REFERENCES payments (id),
    bonus      INTEGER NOT NULL CHECK (bonus > 0),
    PRIMARY KEY (ledger_id, payment_id)
) STRICT;
CREATE INDEX ref_bonus_pays_payment ON ref_bonus_pays (payment_id);
