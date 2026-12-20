-- Частичные возвраты платежа: сколько касса уже вернула частями. Только добавляет столбцы.

-- part_refunded: сколько из amount вернули частичными возвратами, копейки. Возврат остатка снимает с абонента только
-- amount - part_refunded. part_refunded_ext: то же в валюте кассы, как ext_amount: в ней касса присылает суммы.
-- part_refunded_at: когда записан последний частичный возврат, в этот день сводка вычитает его из выручки.
ALTER TABLE payments ADD COLUMN part_refunded INTEGER NOT NULL DEFAULT 0 CHECK (part_refunded >= 0);
ALTER TABLE payments ADD COLUMN part_refunded_ext INTEGER NOT NULL DEFAULT 0 CHECK (part_refunded_ext >= 0);
ALTER TABLE payments ADD COLUMN part_refunded_at INTEGER;
