<script lang="ts" module>
  import { textView } from './configView'

  type Row = ReturnType<typeof textView>

  // Несохранённые правки: ключ и язык, что набрано. Живут вне экрана: после «Да» каркас монтирует его заново,
  // а правка другого языка должна остаться.
  const edits = $state<Record<string, string>>({})
</script>

<script lang="ts">
  import type { AdminSettingResult, AdminTextList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { textSection } from './labels'
  import { trackPending } from './ui/confirms.svelte'
  import Badge from './ui/Badge.svelte'
  import Checkbox from './ui/Checkbox.svelte'
  import { pageOf } from './ui/dataTable'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Sheet from './ui/Sheet.svelte'
  import Table from './ui/Table.svelte'
  import TableFoot from './ui/TableFoot.svelte'
  import Toolbar from './ui/Toolbar.svelte'

  // Тексты списком: текст по-русски, раздел, ключ и метка «изменён». Поиск идёт на сервере, раздел и «Только
  // изменённые» отбирают строки здесь, страницы по 50 строк. Текст открывает правку панелью справа без
  // затемнения: оба языка, что по умолчанию, сохранить и вернуть каждый язык отдельно. Сохранение перечитывает
  // список, но фильтры, страница и несохранённые правки остаются.
  const langs = [
    { id: 'ru', title: 'По-русски' },
    { id: 'en', title: 'По-английски' },
  ] as const

  let q = $state('')
  const PAGE = 50

  let rows = $state<Row[]>([])
  let open = $state('')
  let section = $state('')
  let onlyChanged = $state(false)
  let page = $state(0)
  let error = $state('')
  let note = $state('')
  let loaded = $state(false)

  const id = (key: string, lang: string) => `${key}|${lang}`

  async function load() {
    error = ''
    try {
      const res = await api<AdminTextList>('GET', '/texts' + qs({ q }))
      rows = res.items.map(textView)
      // Правка уже на сервере: дальше поле показывает его текст.
      for (const r of rows) for (const l of langs) if (edits[id(r.key, l.id)] === r[l.id]) delete edits[id(r.key, l.id)]
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  async function save(key: string, lang: string, value: string) {
    error = ''
    note = ''
    try {
      const res = await api<AdminSettingResult>('POST', '/texts/set', { key, lang, value })
      // Ждёт «Да»: срок на плашке в шапке, после «Да» экран перечитается сам.
      note = trackPending(res) ? 'До «Да» в боте действует прежний текст' : 'Сохранено'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  async function reset(key: string, lang: string) {
    error = ''
    try {
      await api('POST', '/texts/reset', { key, lang })
      delete edits[id(key, lang)]
      note = 'Вернули текст по умолчанию'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  const cur = $derived(rows.find((r) => r.key === open))
  // Разделы в порядке первого появления, с числом строк.
  const sections = $derived.by(() => {
    const n = new Map<string, number>()
    for (const r of rows) n.set(textSection(r.key), (n.get(textSection(r.key)) ?? 0) + 1)
    return [...n]
  })
  const shown = $derived(rows.filter((r) => (!section || textSection(r.key) === section) && (!onlyChanged || r.changedRu || r.changedEn)))
  const view = $derived(pageOf(shown.length, PAGE, page))

  // Список стал короче (поиск, фильтр): страница не уходит за последнюю.
  $effect(() => {
    if (page !== view.page) page = view.page
  })

  function search() {
    page = 0
    void load()
  }
  const changed = (r: Row, lang: string) => (lang === 'ru' ? r.changedRu : r.changedEn)
  const def = (r: Row, lang: string) => (lang === 'ru' ? r.defaultRu : r.defaultEn)

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Тексты" note="Что пишут бот, кабинет и письма. Подстановки в фигурных скобках заменяются сами." />
<div class="texts-bar">
  <Toolbar bind:q placeholder="Поиск по ключу или тексту" onsearch={search}>
    <button>Найти</button>
    <select
      aria-label="Раздел"
      value={section}
      onchange={(e) => {
        section = e.currentTarget.value
        page = 0
      }}
    >
      <option value="">Все разделы</option>
      {#each sections as [t, n] (t)}<option value={t}>{t} ({n})</option>{/each}
    </select>
    <Checkbox label="Только изменённые" bind:checked={onlyChanged} onchange={() => (page = 0)} />
  </Toolbar>
</div>
{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note && !cur}<p class="ok" role="status">{note}</p>{/if}

{#snippet text(r: Row)}<button class="nm" onclick={() => (open = r.key)}>{r.ru.trim() || 'пусто'}</button>{/snippet}
{#snippet sec(r: Row)}<span class="sec">{textSection(r.key)}</span>{/snippet}
{#snippet key(r: Row)}<code>{r.key}</code>{/snippet}
{#snippet mark(r: Row)}{#if r.changedRu || r.changedEn}<Badge tone="info">изменён</Badge>{/if}{/snippet}
{#if loaded}
  <div class="texts">
    <Table
      rows={shown.slice(view.from, view.to)}
      key={(r) => r.key}
      empty="Ничего не нашли"
      cols={[
        { label: 'Текст', wrap: true, cell: text },
        { label: 'Раздел', nowrap: true, cell: sec },
        { label: 'Ключ', nowrap: true, cell: key },
        { label: 'Состояние', nowrap: true, cell: mark },
      ]}
    />
    {#if shown.length}<TableFoot from={view.from} to={view.to} total={shown.length} pages={view.pages} bind:page />{/if}
  </div>
{/if}

{#if cur}
  <Sheet label="Текст {cur.key}" modal={false} onclose={() => (open = '')}>
    <div class="bar">
      <div class="text">
        <h2>{textSection(cur.key)}</h2>
        <code>{cur.key}</code>
      </div>
      <button type="button" class="btn quiet icon" title="Закрыть" aria-label="Закрыть" onclick={() => (open = '')}><Icon name="x" /></button>
    </div>
    <div class="ed">
      <p class="muted">Подстановки: {cur.params.length ? cur.params.join(' ') : 'нет'}. До {cur.limit} знаков.</p>
      {#if note}<p class="ok" role="status">{note}</p>{/if}
      {#each langs as l (l.id)}
        <div class="field">
          <label for={id(cur.key, l.id)}>{l.title}{#if changed(cur, l.id)}<Badge tone="info">изменён</Badge>{/if}</label>
          <textarea id={id(cur.key, l.id)} rows="5" maxlength={cur.limit} bind:value={() => edits[id(cur.key, l.id)] ?? cur[l.id], (v) => (edits[id(cur.key, l.id)] = v)}></textarea>
          <small>По умолчанию: {def(cur, l.id)}</small>
          <div class="row">
            <button class="primary" onclick={() => save(cur.key, l.id, edits[id(cur.key, l.id)] ?? cur[l.id])}>Сохранить</button>
            {#if changed(cur, l.id)}<button class="quiet" onclick={() => reset(cur.key, l.id)}>Вернуть по умолчанию</button>{/if}
          </div>
        </div>
      {/each}
    </div>
  </Sheet>
{/if}

<style>
  .nm {
    display: -webkit-box;
    min-height: 0;
    padding: 0;
    overflow: hidden;
    border: 0;
    background: none;
    color: var(--ink);
    text-align: left;
    white-space: normal;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  .nm:hover:not(:disabled) {
    background: none;
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .sec {
    color: var(--ink-3);
  }
  code {
    color: var(--ink-2);
    font-size: 12px;
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 64px;
    padding: 0 16px 0 24px;
    border-bottom: 1px solid var(--rule-2);
  }
  .text {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
  }
  .text h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .ed {
    display: grid;
    gap: 20px;
    padding: 20px 24px 32px;
  }
  .ed p {
    margin: 0;
    font-size: 13px;
  }
  .ed .row {
    margin-top: 4px;
  }
</style>
