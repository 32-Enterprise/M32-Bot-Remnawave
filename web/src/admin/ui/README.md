# Общие блоки админки

Экран админки лежит своим файлом в `web/src/admin/<Экран>.svelte` и подключается в `screens.ts`, пункт меню в `menu.ts`.
Общие блоки ниже. Цвета только из токенов палитры (`var(--bg)`, `--surface`, `--surface-2`, `--text`, `--hint`, `--line`,
`--accent`, `--accent-text`, `--link`, `--danger`, `--ok`, `--warn`), размеры `--radius`, `--radius-sm`. Своих hex,
градиентов и эмодзи нет, это проверяет `layout.test.ts`.

| Блок | Что делает | API |
|---|---|---|
| `ScreenHead.svelte` | шапка экрана | `title`, `note?` (одна строка), сниппет `action` (главное действие справа) |
| `ConfirmBar.svelte` | плашка «Ждёт «Да» в боте до ЧЧ:ММ» | `state` из `confirms.svelte.ts`, ставит каркас, экраны её не рисуют |
| `confirms.svelte.ts` | ожидание «Да» | `trackPending(res)`: ответ с `pending`, `confirm_id`, `expires_at`; `true`, если ждёт «Да». После «Да» каркас монтирует экран заново (событие `RELOAD`), после «Нет» и конца срока плашка пишет короткое сообщение |
| `Table.svelte` | таблица `tbl` | `rows`, `key(row)`, `cols: {label, num?, nowrap?, wrap?, text?(row), cell?: Snippet<[row]>}[]`, `empty?`, `emptyAction?` (сниппет: кнопка первого действия в пустой таблице); подпись колонки уходит в `data-label`. `nowrap` для дат и меток, `wrap` для колонки длинного текста |
| `Toolbar.svelte` | строка поиска над таблицей | `bind:q`, `placeholder?`, `onsearch()` по Enter, фильтры детьми |
| `Toggle.svelte` | флаг переключателем | `bind:checked`, `label`, `hint?`, `disabled?`, `onchange?(on)` |
| `Money.svelte` | сумма в рублях | `bind:kop` (копейки или `null`, пока ввод не разобран), `label`, `id`, `hint?` |
| `money.ts` | деньги на экране | `rub(kop)` «1 990,00 ₽», `parseRub(s)`, `rubField(kop)` для поля |
| `Field.svelte` | поле формы с подписью | `label`, `id`, `hint?`, `wide?` (на обе колонки `.form2`), поле детьми |
| `Stats.svelte` | полоса ключевых цифр | `items: {label, value, note?, tone?: 'ok'\|'warn'\|'danger', delta?: {text, dir: 'up'\|'down'\|'flat', tone: 'ok'\|'danger'\|'muted'}}[]`; `delta` рисует стрелку к прошлому периоду |
| `Pill.svelte` | метка состояния в таблице | `tone?: 'ok'\|'warn'\|'danger'\|'info'\|'muted'`, слово детьми; рядом с текстом ставится после элемента (`<span>` или `<a>`) |
| `Arrow.svelte` | стрелка к прошлому периоду | `dir: 'up'\|'down'\|'flat'`, цвет от текста рядом |
| `Note.svelte` | тонкая заметка | `tone?: 'info'\|'warn'\|'danger'`, текст детьми |
| `DangerZone.svelte` | опасная зона внизу экрана | `title`, `note?`, кнопки `class="danger"` детьми |
| `Sidebar.svelte` | тёмное боковое меню с группами | ставит каркас (`App.svelte`); значок группы цветом `tone` из `menu.ts` |

Классы стиля админки (`style.css`, `controls.css`, `blocks.css`, `tables.css`, `responsive.css`) для разметки: `.form2` (форма в две колонки), `.split` (превью рядом с настройкой), `section.box`
(блок на поверхности), `.row`, `.who` и `.initial t0..t3` (кружок с буквой абонента), `.muted`, `.err`, `.ok`, `.warn`, `.num`, `dl.kv`; кнопки `primary`, `danger`, `quiet`.
На ширине до 860 пикселей меню прячется в кнопку, `.form2` и `.split` в одну колонку, до 640 таблицы становятся карточками.
