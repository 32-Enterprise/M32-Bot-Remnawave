-- Срок и цена своей покупки у подписки: возврат платежа переводит в дни то, что не покрыл баланс, по ним, а не по
-- подарку. Только добавляет столбцы.

-- paid_days, paid_price: срок и цена своей покупки, которой оплачен идущий срок, копейки. 0: своих оплаченных дней
-- в идущем сроке нет. У платных подписок до этой миграции они равны сроку и цене подписки.
ALTER TABLE subscriptions ADD COLUMN paid_days INTEGER NOT NULL DEFAULT 0 CHECK (paid_days >= 0);
ALTER TABLE subscriptions ADD COLUMN paid_price INTEGER NOT NULL DEFAULT 0 CHECK (paid_price >= 0);
UPDATE subscriptions SET paid_days = period_days, paid_price = price WHERE trial = 0 AND price > 0 AND period_days > 0;
