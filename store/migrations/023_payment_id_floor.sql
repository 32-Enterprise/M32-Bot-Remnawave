-- Платежи: граница номеров и отметка «на проверке».

-- Нижняя граница номеров платежей. Номер платежа уходит в кассу номером заказа. После восстановления из бэкапа SQLite
-- отдала бы новым платежам номера, выданные уже после бэкапа, и касса приняла бы новый платёж за прежний. Восстановление
-- поднимает границу выше прежних номеров, новые платежи получают номер выше и таблицы, и границы.
-- IF NOT EXISTS: восстановление старого бэкапа создаёт таблицу таким же запросом (paymentFloorTable) до запуска миграций.
CREATE TABLE IF NOT EXISTS payment_id_floor (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    floor INTEGER NOT NULL
) STRICT;

-- review: касса подтвердила оплату не на ту сумму, платёж ждёт админа. status у него failed: сверка такой платёж
-- не опрашивает и не объявляет истёкшим. Ждущие платежи, о сумме которых админам уже писали, сразу на проверке.
ALTER TABLE payments ADD COLUMN review INTEGER NOT NULL DEFAULT 0 CHECK (review IN (0, 1));
UPDATE payments SET status = 'failed', review = 1
WHERE status = 'pending' AND id IN (SELECT CAST(ref AS INTEGER) FROM notices WHERE kind = 'amount_mismatch');
