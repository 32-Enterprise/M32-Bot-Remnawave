<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-dark.svg">
    <img src="docs/assets/hero-light.svg" alt="M32: продажа VPN-подписок для Remnawave. Бот в Telegram, кабинет абонента и админка" width="100%">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/32-Enterprise/Worker/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/32-Enterprise/Worker/ci.yml?branch=main&style=flat-square&label=CI&labelColor=22201b" alt="CI"></a>
  <img src="https://img.shields.io/badge/Go-1.26-1f6b5b?style=flat-square&labelColor=22201b&logo=go&logoColor=white" alt="Go 1.26">
  <img src="https://img.shields.io/badge/Remnawave-2.x%20%C2%B7%203.x-1f6b5b?style=flat-square&labelColor=22201b" alt="Remnawave 2.x и 3.x">
  <img src="https://img.shields.io/badge/кассы-32-c9962b?style=flat-square&labelColor=22201b" alt="32 кассы">
  <img src="https://img.shields.io/badge/лицензия-MIT-1f6b5b?style=flat-square&labelColor=22201b" alt="MIT">
  <a href="https://t.me/+ZUQKZrLu4F83NTYy"><img src="https://img.shields.io/badge/сообщество-Telegram-238b74?style=flat-square&labelColor=22201b&logo=telegram&logoColor=white" alt="Сообщество в Telegram"></a>
</p>

<p align="center">
  <a href="#возможности"><b>Возможности</b></a>&nbsp;&nbsp;·&nbsp;&nbsp;<a href="#оплата"><b>Оплата</b></a>&nbsp;&nbsp;·&nbsp;&nbsp;<a href="#надёжность-и-безопасность"><b>Безопасность</b></a>&nbsp;&nbsp;·&nbsp;&nbsp;<a href="#архитектура"><b>Архитектура</b></a>&nbsp;&nbsp;·&nbsp;&nbsp;<a href="#установка"><b>Установка</b></a>&nbsp;&nbsp;·&nbsp;&nbsp;<a href="#сообщество"><b>Сообщество</b></a>
</p>

<br>

**M32** продаёт VPN-подписки на панели Remnawave. Абонент покупает и подключается в Telegram-боте или в кабинете,
владелец управляет всем из веб-админки. Это один бинарник на Go с базой SQLite, ставится на сервер одной командой.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/screens-dark.svg">
    <img src="docs/assets/screens-light.svg" alt="Админка со сводкой, кабинет в Mini App и экран подписки в боте" width="100%">
  </picture>
</p>

## Возможности

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/features-dark.svg">
    <img src="docs/assets/features-light.svg" alt="Абоненту: всё в чате с ботом. Кабинет: Mini App и сайт. Владельцу: админка и уведомления" width="100%">
  </picture>
</p>

<details>
<summary><b>Все возможности списком</b></summary>

**Абоненту**

- **Пробный период** одной кнопкой: по желанию только подписчикам канала или за символическую сумму с тарифом после него.
- **Покупка**: тариф, срок, оплата. Если денег не хватает, бот называет недостачу, после пополнения подписка оформляется сама.
- **Тариф и докупка**: смена тарифа со следующего периода, докупка трафика и устройств.
- **Подключение**: одна кнопка открывает приложение с уже добавленной подпиской, QR и ссылка для других устройств.
- **Устройства**: список с именами, приложением и временем подключения, отвязка по одному или всех сразу.
- **Продление**: автопродление с баланса, картой или СБП по согласию, звёздами Telegram.
- **Подарки и рефералка**: подписка в подарок по ссылке или QR, реферальная ссылка с начислениями, промокоды.
- **Поддержка**: сообщение боту, ответ приходит в тот же чат.
- **Языки**: русский и английский по языку Telegram.

**Кабинет**

Та же покупка, пополнение, устройства, подарки и рефералка в Mini App внутри Telegram и на сайте. Вход в Telegram без
пароля, в браузере через подтверждение в боте или по коду из письма. Почту и Telegram можно связать в одном аккаунте,
кабинет ставится на телефон как приложение.

**Владельцу и команде**

- **Веб-админка**: абоненты, платежи, тарифы, промокоды, тексты, настройки, кассы, журнал действий, сводка.
- **Уведомления** по темам группы: платежи, пробные, новые, поддержка, ошибки, безопасность, итог дня. Кнопки «Бан» и «+7 дней» под событием.
- **Команда**: помощники с отдельными правами. Деньги, реквизиты, ключи касс и тексты оплаты меняются только после подтверждения владельцем в Telegram.
- **Рассылки** по сегментам, с тестом себе и прогрессом, продолжаются после перезапуска.
- **Рост**: кампании со ссылками, запуски, новые абоненты, оплаты, выручка и доля партнёра.
- **Удержание**: мягкий доступ после окончания подписки на отдельном скваде, напоминания до и после окончания.
- **Переезд**: перенос абонентов из панели Remnawave со сроками, лимитами и ссылками, без переподключения, и из бэкапа
  Bedolaga или remnashop с балансами, рефералами и промокодами ([как переехать](docs/migrate.md)).
- **Техработы** включаются кнопкой: абоненты видят текст, оплаты и панель продолжают работать.

</details>

## Оплата

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/pay-dark.svg">
    <img src="docs/assets/pay-light.svg" alt="32 кассы за одним интерфейсом, автоплатёж через ЮKassa, Т-Банк и CloudPayments" width="100%">
  </picture>
</p>

Автоплатёж картой и СБП работает через ЮKassa, Т-Банк и CloudPayments. Согласие привязано к сумме и сроку: при смене
цены абонент подтверждает новую сумму, отключить автоплатёж можно одной кнопкой. Ключи каждой кассы:
[docs/gateways.md](docs/gateways.md), новая касса добавляется по [инструкции](docs/add-gateway.md).

## Надёжность и безопасность

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/trust-dark.svg">
    <img src="docs/assets/trust-light.svg" alt="Деньги не теряются, опасное только после «Да», вход в два шага, секреты зашифрованы, релизы подписаны" width="100%">
  </picture>
</p>

Об уязвимостях сообщайте приватно по [SECURITY.md](SECURITY.md).

## Архитектура

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/arch-dark.svg">
    <img src="docs/assets/arch-light.svg" alt="Бот, кабинет и админка вызывают одно ядро с SQLite, панель получает изменения через очередь" width="100%">
  </picture>
</p>

- **База главная, панель догоняет.** Деньги и срок подписки пишутся одной транзакцией, панель получает изменения
  через очередь с повторами. Если панель недоступна, покупка всё равно проходит.
- **Одно ядро.** Бот, кабинет и админка вызывают одни и те же сценарии, покупка написана и проверена один раз.
- **Настройка без кода.** В окружении только токен бота, Telegram ID владельца, адрес панели и ключ шифрования.
  Тарифы, тексты, кассы и уведомления настраиваются в админке без перезапуска.

## Установка

Нужен сервер с Debian 12+ или Ubuntu 22.04+ и домен.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/install-dark.svg">
    <img src="docs/assets/install-light.svg" alt="Установщик спрашивает токен бота, Telegram ID, домен и адрес панели и запускает службу" width="100%">
  </picture>
</p>

```bash
curl -fsSL https://raw.githubusercontent.com/32-Enterprise/Worker/main/install/install.sh | sudo bash
```

Установщик проверяет подпись релиза и каждый ответ, ставит службу в песочнице systemd и настраивает https.
Если порты 80 и 443 уже заняты, он ничего не меняет и выводит готовый конфиг nginx.

| Действие | Команда |
|---|---|
| Обновление | `sudo worker update`: бэкап перед обновлением, откат при неудаче |
| Бэкап | `sudo -u worker worker backup`, ежедневный делается сам |
| Восстановление | `sudo -u worker worker restore <файл>` при остановленной службе |
| Перенос из панели | `sudo -u worker worker import panel`, затем с `--apply`, служба остановлена |
| Переезд из другого бота | `sudo -u worker worker import bot <bedolaga\|remnashop> <файл>`, затем с `--apply`, служба остановлена ([подробно](docs/migrate.md)) |

Подробно: [установка и обновление](docs/install.md), [переезд из другого бота](docs/migrate.md), [выпуск релизов](docs/release.md).

## Разработка

```bash
git clone https://github.com/32-Enterprise/Worker.git && cd Worker
cp .env.example .env && chmod 600 .env
make build && ./bin/worker
```

Перед коммитом: `make check` (gofmt, vet, staticcheck, тесты с `-race`) и `make web-check` (типы и тесты фронта,
вес сборки, `npm audit`). CI запускает обе проверки на каждый коммит, fuzz-тесты и проверку уязвимостей отдельно.

## Сообщество

<a href="https://t.me/+ZUQKZrLu4F83NTYy"><img src="docs/assets/community.svg" alt="Сообщество M32 в Telegram: открыть чат" width="100%"></a>

## Лицензия

[MIT](LICENSE) © 32-Enterprise
