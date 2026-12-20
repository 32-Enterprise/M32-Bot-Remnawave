# Кассы

Все кассы выключены по умолчанию. Чтобы включить: заполните ключи кассы в админке, включите `<касса>.enabled`,
в кабинете кассы укажите адрес уведомлений `https://<ваш адрес>/pay/<касса>`.

«Проверена вживую» значит, что настоящий платёж прошёл на тестовом сервере. Остальные кассы проверены
на записанных примерах ответов и уведомлений: протокол восстановлен по документации и открытым реализациям.

| Касса | Что принимает | Ключи | Уведомления | Проверена вживую |
|---|---|---|---|---|
| Ручной перевод | перевод по реквизитам, админ подтверждает | `manual.details` | нет | нет |
| Telegram Stars | звёзды, автоплатёж | `stars.rate` | через бота | нет |
| ЮKassa | карты, СБП | `yookassa.shop_id`, `yookassa.secret_key` | только с адресов ЮKassa, сверка с API | нет |
| CryptoBot | крипта в Telegram | `cryptobot.token` | подпись HMAC | нет |
| Platega | СБП, карты | `platega.merchant_id`, `platega.secret` | сверка с API | нет |
| Heleket | крипта, счёт в рублях | `heleket.merchant`, `heleket.api_key` | подпись md5 в теле | нет |
| ЮMoney | кошелёк ЮMoney, карты | `yoomoney.wallet`, `yoomoney.notification_secret`, `yoomoney.token` | подпись sha1 | нет |
| FreeKassa | карты, СБП, кошельки | `freekassa.shop_id`, `freekassa.secret1`, `freekassa.secret2`, `freekassa.api_key` | подпись md5, только с адресов FreeKassa | нет |
| WATA | карты, СБП | `wata.token` | подпись RSA | нет |
| Cryptomus | крипта, счёт в рублях | `cryptomus.merchant_id`, `cryptomus.api_key` | подпись md5 в теле | нет |
| Robokassa | карты, СБП | `robokassa.login`, `robokassa.password1`, `robokassa.password2`, `robokassa.hash` | подпись по паролю 2, ответ `OK<номер>` | нет |
| Lava | карты, СБП | `lava.shop_id`, `lava.secret_key`, `lava.hook_key` | подпись HMAC-SHA256 | нет |
| CloudPayments | карты | `cloudpayments.public_id`, `cloudpayments.api_secret` | подпись HMAC-SHA256, ответ `{"code":0}`, адрес Pay, Fail, Refund в кабинете | нет |
| PayPalych | карты, СБП | `paypalych.token`, `paypalych.shop_id` | подпись md5, Result URL в кабинете | нет |
| Tribute | донат через Telegram | `tribute.api_key`, `tribute.link` | подпись HMAC-SHA256; сумму абонент вводит сам, платёж находится по Telegram ID и сумме; донат без своего счёта (не та сумма, счёт истёк) сам не зачисляется: админам тревога, абоненту «платёж на проверке» | нет |
| MulenPay | карты, СБП | `mulenpay.api_key`, `mulenpay.shop_id`, `mulenpay.secret_key` | подпись sha1 в теле, сумма и статус только из API | нет |
| Antilopay | СБП, карты, SberPay | `antilopay.project_id`, `antilopay.secret_id`, `antilopay.private_key`, `antilopay.public_key` | подпись RSA | нет |
| SeverPay | карты, СБП | `severpay.mid`, `severpay.token` | подпись HMAC-SHA256, ответ `{"status":true}` | нет |
| RollyPay | СБП, карты | `rollypay.api_key`, `rollypay.signing_secret` | подпись HMAC-SHA256, оплата подтверждается API | нет |
| AuraPay | СБП, карты | `aurapay.api_key`, `aurapay.shop_id`, `aurapay.secret_key` | подпись HMAC-SHA256 по полям | нет |
| CisPay | карты, СБП | `cispay.shop_id`, `cispay.api_key` | подпись HMAC-SHA256, оплата подтверждается API | нет |
| Kassa AI | СБП, карты, SberPay | `kassaai.shop_id`, `kassaai.api_key`, `kassaai.secret2`, `kassaai.server_ip` | подпись md5, ответ `YES` | нет |
| RioPay | карты, СБП | `riopay.api_token`, `riopay.webhook_secret` | подпись HMAC-SHA512, оплата подтверждается API | нет |
| PayPear | СБП, карты, SberPay, T-Pay | `paypear.shop_id`, `paypear.secret_key` | подписи нет, статус и сумма только из API | нет |
| Overpay | карты, СБП | `overpay.username`, `overpay.password`, `overpay.project_id`, сертификат по желанию | подписи нет, статус и сумма только из API, при недоступном API отказ | нет |
| Это платежи | карты, СБП | `etoplatezhi.project_id`, `etoplatezhi.secret_key` | подпись HMAC-SHA512 в теле | нет |
| Jupiter | СБП, перевод в банк | `jupiter.token`, `jupiter.secret` | подпись HMAC-SHA256 по полям, ответ `{"status":"ok"}` | нет |
| TabPay | карты, СБП | `tabpay.api_key`, `tabpay.webhook_secret` | подпись HMAC-SHA256 с меткой времени, оплата подтверждается API | нет |
| ParityPay | СБП, карты | `paritypay.shop_id`, `paritypay.secret_key`, `paritypay.callback_secret` | подпись HMAC-SHA256 по полям, оплата подтверждается API | нет |
| Donut | карты, СБП | `donut.token`, `donut.secret`, `donut.phone` | подпись HMAC-SHA256 по полям; касса требует телефон, берётся один из настроек | нет |
| T-Bank | карты, СБП, T-Pay | `tbank.terminal_key`, `tbank.password` | подпись Token SHA-256, ответ `OK` | нет |
| Stripe | зарубежные карты | `stripe.secret_key`, `stripe.webhook_secret`, `stripe.currency`, `stripe.rate` | подпись Stripe-Signature с меткой времени; курс задаёт владелец, без курса касса не видна | нет |

## Какая касса что делает с вебхуком

- **Подписанный вебхук** проверяется подписью кассы. Часть касс дополнительно сверяет оплату с API (RollyPay, CisPay, RioPay, TabPay, ParityPay).
- **Вебхук без подписи** (PayPear, Overpay, MulenPay без подписи) только сигнал: статус и сумма берутся из API кассы. Если API недоступен, оплата не зачисляется, касса повторит уведомление.
- **Касса ждёт своё слово в ответе** (FreeKassa и Kassa AI `YES`, Robokassa `OK<номер>`, T-Bank `OK`, CloudPayments `{"code":0}`, SeverPay `{"status":true}`, Jupiter `{"status":"ok"}`): M32 отвечает этим словом сам.
- **Частичный возврат** не отменяет зачисление и баланс не меняет: сумма возврата записывается у платежа, админы
  получают тревогу в теме платежей с суммой нового возврата и правят баланс сами, предупреждение пишется в журнал.
  CloudPayments присылает каждый возврат отдельно с его номером (`TransactionId`), у ЮKassa API отдаёт сумму всех
  возвратов по платежу (`refunded_amount`), Stripe тоже (`amount_refunded` в `charge.refunded`): повтор уведомления
  ничего не добавляет. Когда вернули всё, с абонента снимается только остаток: сумма платежа минус записанные частичные
  возвраты. Сводка, итог дня, выручка кассы и отчёт кампании вычитают частичные возвраты в день последнего из них,
  «Возвраты» считают такой платёж один раз за период.
- **Тестовые режимы.** CloudPayments: тестовые платежи не зачисляются, пока не включена `cloudpayments.test`.
  Robokassa: `robokassa.test` и тестовые пароли включайте только на тестовом стенде, иначе любой «оплатит» бесплатно.

## Автоплатёж

Автоплатёж включается настройкой `recurring.enabled` и работает с кассами, которые умеют списывать по сохранённому
способу оплаты. Абонент даёт согласие при оплате, способ оплаты (ссылка кассы, не номер карты) хранится зашифрованным
тем же ключом, что секреты настроек. Списание идёт за `recurring.before_hours` часов до окончания подписки, подтверждает
его уведомление кассы с проверкой подписи и суммы.

| Касса | Что сохраняется | Отзыв у кассы | Заметки |
|---|---|---|---|
| ЮKassa | номер способа оплаты (`payment_method.id`) | нет такого метода, способ перестаёт использоваться | автоплатежи в боевом магазине включает менеджер ЮKassa |
| Т-Банк | `RebillId` из уведомления о родительском платеже | `RemoveCard` | у `Charge` нет ключа идемпотентности, ядро не повторяет вызов для одной попытки |
| CloudPayments | токен карты из уведомления Pay | нет такого метода, способ перестаёт использоваться | токен приходит, если у сайта включены безакцептные платежи |
| Platega | номер СБП-подписки | отмена подписки в API Platega | подписку ведёт Platega: сама списывает цену тарифа раз в его срок от первой оплаты, `recurring.before_hours` к ней не относится. Подписки магазину включает менеджер Platega, после этого включите `platega.subscriptions`. Тарифы сроком до 31 дня с ценой целыми рублями |
