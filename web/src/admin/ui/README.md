# Общие блоки админки

Экран админки лежит своим файлом в `web/src/admin/<Экран>.svelte` и подключается в `screens.ts`, пункт меню и адрес
в `menu.ts` (там же таблица прежних адресов `LEGACY`). Общие блоки ниже. Основа из палитры (`tokens.css`): фон,
поверхности, линию, текст и подсказку даёт палитра, из них выведена шкала `--n1..--n11` и токены `--sheet` (карточка
и поле), `--ink-2`, `--rule`, `--fill-1..3`, `--side` (подложка меню с оттенком бренда 5%, в тёмной 7%).
Из палитры же `--accent` и `--accent-text` (главная кнопка, выбранный пункт меню, включённый переключатель), `--link`
(ссылки, выбранная вкладка, данные графиков) и `--focus` (фокус). Статусы свои: `--ok`, `--warn`, `--danger`,
`--muted` (точка) с `-fg` (слово) и `-bg` (фон метки). Своих hex и эмодзи нет. Карточки с радиусом 16 и тенью
`--card-shadow`, всплывающее с `--pop-shadow`, кнопки таблетками (`--r-pill`).
Где законен цвет бренда, проверяет `look.test.ts`.

## Набор частей

Экраны собираются из частей ниже. Части без логики экранов, цвет только из токенов.

| Часть | Что делает | API |
|---|---|---|
| `PageHeader.svelte` | заголовок страницы | `title`, `crumbs?: {title, href?}[]`, `description?`, сниппет `actions` (справа) |
| `Button.svelte` | кнопка или ссылка-кнопка | `variant?: 'primary'\|'secondary'\|'quiet'\|'danger'`, `size?: 32\|36`, `href?`, `icon?`, `label?` (для кнопки-значка), `type?`, `disabled?`, `expanded?`, `onclick?`, подпись детьми |
| `Input.svelte` | поле с подписью | `bind:value`, `id`, `label?`, `hint?`, `error?`, `type?`, `placeholder?`, `inputmode?`, `oninput?(value)` |
| `Select.svelte` | выбор из списка | `bind:value`, `id`, `label?`, `options: {value, label}[]`, `onchange?(value)` |
| `Switch.svelte` | переключатель без подписи на экране | `bind:checked`, `label` (для чтения с экрана), `disabled?`, `onchange?(on)` |
| `Checkbox.svelte` | флажок с подписью | `bind:checked`, `label`, `disabled?`, `onchange?(on)` |
| `Badge.svelte` | метка статуса: точка и слово | `tone?: 'ok'\|'warn'\|'danger'\|'info'\|'muted'`, слово детьми; `Pill.svelte` прежнее имя, держит тип `Tone` для моделей |
| `Card.svelte` | карточка | `title?`, `description?`, `id?`, `flush?` (тело без отступов), сниппеты `actions`, тело детьми |
| `Stat.svelte` | цифра на карточке | `label`, `value`, `unit?`, `delta?: {dir, text}` (изменение словами), `note?` |
| `Tabs.svelte` | вкладки, выбранная линией бренда | `items: {id, title, count?}[]`, `bind:value`, `label`, `panel?`, `onchange?(id)`; стрелки влево и вправо |
| `Sheet.svelte` | панель справа поверх экрана | `label`, `wide?`, `modal?` (`false`: без затемнения, страница под панелью живая), `onclose`, содержимое детьми; Esc и затемнение закрывают, на телефоне во весь экран |
| `Dialog.svelte` | окно подтверждения | `title`, `description?`, `onclose`, тело детьми, сниппет `actions` |
| `DataTable.svelte` | таблица списка | `cols: Col[]` (`id`, `label`, `num?`, `nowrap?`, `wrap?`, `main?` название строки, `sort?(a, b)`, `text?(row)`, `cell?` сниппет), `rows` (`null`: скелет), `key(row)`, `label`; поиск `bind:q` с `search` (подсказка) и `match?(row, q)` у себя или `onsearch?(q)` на сервере; сниппеты `filters`, `actions`; страницы по `pageSize` или `more` («Ещё» с сервера, `null`: больше нет) с подписью `shown`; `empty`, `emptyAction`; `href?(row)` строка целиком ведёт в карточку, `selected` ключ открытой. До 900 точек строки карточками |
| `TableBar.svelte` | строка над `DataTable` | `bind:q`, `search` (подсказка), `onsearch?(q)`, сниппеты `filters`, `actions` |
| `TableFoot.svelte` | подвал `DataTable` | `from`, `to`, `total`, `pages`, `bind:page`; с `more` подпись `shown` и «Ещё» |
| `Empty.svelte` | пустое состояние одной строкой | `text`, сниппет `action?` |
| `Skeleton.svelte` | полосы на время загрузки | `rows?`, `height?` |

## Прежние блоки

| Блок | Что делает | API |
|---|---|---|
| `ScreenHead.svelte` | название и пояснение экрана | `title`, `note?`, сниппет `action`: всё уходит в заголовок страницы каркаса (`shell.head`, `shell.actions`), на листе экран ничего не рисует |
| `ConfirmBar.svelte` | плашка «Ждёт «Да» в боте до ЧЧ:ММ» | `state` из `confirms.svelte.ts`, ставит каркас, экраны её не рисуют |
| `confirms.svelte.ts` | ожидание «Да» | `trackPending(res)`: ответ с `pending`, `confirm_id`, `expires_at`; `true`, если ждёт «Да». После «Да» каркас монтирует экран заново (событие `RELOAD`), после «Нет» и конца срока плашка пишет короткое сообщение |
| `Table.svelte` | таблица `tbl` | `rows`, `key(row)`, `cols: {label, num?, nowrap?, wrap?, text?(row), cell?: Snippet<[row]>}[]`, `empty?`, `emptyAction?` (сниппет: кнопка первого действия в пустой таблице); подпись колонки уходит в `data-label`. `nowrap` для дат и меток, `wrap` для колонки длинного текста |
| `Toolbar.svelte` | строка поиска над таблицей | `bind:q`, `placeholder?`, `onsearch()` по Enter, фильтры детьми |
| `Toggle.svelte` | строка-флаг: подпись и `Switch` справа | `bind:checked`, `label`, `hint?`, `disabled?`, `bare?` (подпись только для чтения с экрана), `onchange?(on)` |
| `Money.svelte` | сумма в рублях | `bind:kop` (копейки или `null`, пока ввод не разобран), `label`, `id`, `hint?` |
| `money.ts` | деньги на экране | `rub(kop)` «1 990,00 ₽», `parseRub(s)`, `rubField(kop)` для поля |
| `Line.svelte` | строка настройки на листе: слева название и пояснение, справа поле, значение или кнопки | `label`, `hint?`, `id?` (название подписывает поле), `href?` (строка целиком ссылка со стрелкой), правая часть детьми |
| `Field.svelte` | поле формы с подписью | `label`, `id`, `hint?`, `wide?` (на обе колонки `.form2`), поле детьми |
| `Stats.svelte` | полоса ключевых цифр | `items: {label, value, note?, tone?: 'ok'\|'warn'\|'danger', delta?: {text, dir: 'up'\|'down'\|'flat', tone: 'ok'\|'danger'\|'muted'}}[]`; `delta` рисует стрелку к прошлому периоду |
| `Arrow.svelte` | стрелка к прошлому периоду | `dir: 'up'\|'down'\|'flat'`, цвет от текста рядом |
| `Note.svelte` | тонкая заметка | `tone?: 'info'\|'warn'\|'danger'`, текст детьми |
| `DangerZone.svelte` | опасная зона внизу экрана | `title`, `note?`, кнопки `class="danger"` детьми |
| `AppShell.svelte`, `Sidebar.svelte` | каркас: меню слева (знак, название и бот, поиск ⌘K, разделы, внизу «Настройки» и кто вошёл), заголовок страницы с ожиданием «Да» и действиями экрана; до 900 точек шапка с кнопкой меню, меню выезжает слева | ставит `App.svelte` |
| `NavList.svelte` | меню плоским списком: одиночные разделы сверху, остальные группами с подписью; справа только счётчики ждущих платежей и заявок на вывод | `sections`, `current`, `live` (ответ `/menu`), `onnavigate?`; значки пунктов в `navIcons.ts` |
| `MeMenu.svelte` | тема (тёмная, светлая, как в системе) и выход | `onlogout`, `onclose`, `place?: 'up'\|'down'` |
| `BarActions.svelte` | действия экрана справа в заголовке страницы | действия детьми: экран рисует их у себя, каркас показывает в заголовке |
| `Icon.svelte` | залитый двухтоновый значок, по умолчанию 16×16, тем же языком, что в кабинете; у пункта меню с `aria-current` залит целиком | `name` из `icons.ts`, `size?` |
| `shell.svelte.ts` | состояние каркаса | `shell.head`, `shell.actions`, `shell.search`, `shell.menu` (меню телефона), `openSearch()` |

Классы стиля админки (`tokens.css`, `style.css`, `controls.css`, `blocks.css`, `tables.css`, `responsive.css`) для разметки: `.form2` (форма в две колонки), `.split` (превью рядом с настройкой), `section.box`
(блок на листе), `.sec-h` (заголовок блока без коробки), `.big`, `.mid` и `.u` (крупные цифры и мелкая часть), `.delta up|down|flat`, `.row`, `.who` и `.initial t0..t3` или `.av v1..v3` (кружок с буквой),
`.muted`, `.err`, `.ok`, `.warn`, `.num`, `.mono`, `.kbd`, `dl.kv`, `.seg` (сегменты с `aria-pressed`); кнопки `primary`, `danger`, `quiet`, ссылки-кнопки `.btn` (`primary`, `ghost`, `sm`, `lg`).
До 900 точек меню выезжает по кнопке в шапке, `DataTable` строками-карточками; до 760 `.form2` в одну колонку; до 640 прежние таблицы `.tbl` карточками.
