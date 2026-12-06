<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import {
    customJSON,
    customProblem,
    itemTitle,
    maxInRow,
    maxRows,
    menuJSON,
    menuProblem,
    moveItem,
    nextCustomID,
    parseCustom,
    parseMenu,
    styles,
    type Custom,
    type Draft,
  } from './designView'

  let { design, draft = $bindable(), onsaved }: { design: AdminDesign; draft: Draft; onsaved: (msg: string) => void } = $props()
  let busy = $state(false)
  let error = $state('')
  let hint = $state('')
  let dragging = $state('')

  const rows = $derived(parseMenu(draft.menu ?? design.menu))
  const custom = $derived(parseCustom(draft.custom ?? design.custom))
  const builtins = $derived(Object.fromEntries(design.items.map((i) => [i.id, i.text])))
  const used = $derived(new Set(rows.flat()))
  const free = $derived([...design.items.map((i) => i.id), ...custom.map((c) => `c:${c.id}`)].filter((it) => !used.has(it)))
  const problem = $derived(menuProblem(rows) || customProblem(custom))
  const dirty = $derived(draft.menu !== undefined || draft.custom !== undefined)

  function setRows(next: string[][]) {
    draft.menu = menuJSON(next)
  }

  function setCustom(next: Custom[]) {
    draft.custom = customJSON(next)
  }

  function move(item: string, to: number, at: number) {
    const res = moveItem(rows, item, to, at)
    hint = res.hint
    if (!res.hint) setRows(res.rows)
  }

  function remove(item: string) {
    setRows(rows.map((r) => r.filter((x) => x !== item)).filter((r) => r.length > 0))
  }

  function drop(ev: DragEvent, to: number, at: number) {
    ev.preventDefault()
    const item = ev.dataTransfer?.getData('text/plain') || dragging
    dragging = ''
    if (item) move(item, to, at)
  }

  function addCustom(kind: 'url' | 'page') {
    const id = nextCustomID(custom)
    if (!id) return
    setCustom([...custom, kind === 'url' ? { id, text: 'Ссылка', url: 'https://' } : { id, text: 'Страница', title: 'Заголовок', body: 'Текст' }])
  }

  function editCustom(id: number, patch: Partial<Custom>) {
    setCustom(custom.map((c) => (c.id === id ? { ...c, ...patch } : c)))
  }

  function dropCustom(id: number) {
    setCustom(custom.filter((c) => c.id !== id))
    remove(`c:${id}`)
  }

  async function save() {
    busy = true
    error = ''
    try {
      if (draft.custom !== undefined) await api('POST', '/settings/set', { key: 'bot.custom', value: draft.custom })
      if (draft.menu !== undefined) await api('POST', '/settings/set', { key: 'bot.menu', value: draft.menu })
      draft.menu = undefined
      draft.custom = undefined
      onsaved('Меню сохранено, бот применит его в течение 5 секунд')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  async function reset() {
    busy = true
    error = ''
    try {
      await api('POST', '/settings/reset', { key: 'bot.menu' })
      draft.menu = undefined
      onsaved('Меню как по умолчанию')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<p class="muted">
  Перетащите кнопку в другой ряд или на место. В ряду до {maxInRow} кнопок, рядов до {maxRows}. «Купить» и «Моя подписка» обязательны. Пункт, который
  абоненту сейчас не положен (пробный уже брал, раздел выключен), бот пропустит.
</p>
<div class="rows">
  {#each rows as row, i (i)}
    <div class="mrow" role="list" ondragover={(e) => e.preventDefault()} ondrop={(e) => drop(e, i, row.length)}>
      {#each row as it, j (it)}
        <span
          class="chip"
          role="listitem"
          draggable="true"
          ondragstart={(e) => ((dragging = it), e.dataTransfer?.setData('text/plain', it))}
          ondrop={(e) => (e.stopPropagation(), drop(e, i, j))}
          ondragover={(e) => e.preventDefault()}
        >
          {itemTitle(it, builtins, custom)}
          <button class="mini" title="В ряд выше" disabled={i === 0} onclick={() => move(it, i - 1, rows[i - 1]?.length ?? 0)}>↑</button>
          <button class="mini" title="В ряд ниже" onclick={() => move(it, i + 1, 0)}>↓</button>
          <button class="mini" title="Левее" disabled={j === 0} onclick={() => move(it, i, j - 1)}>←</button>
          <button class="mini" title="Убрать из меню" onclick={() => remove(it)}>✕</button>
        </span>
      {/each}
    </div>
  {/each}
  <div class="mrow new" role="list" ondragover={(e) => e.preventDefault()} ondrop={(e) => drop(e, rows.length, 0)}>Перетащите сюда для нового ряда</div>
</div>
{#if hint}<p class="err">{hint}</p>{/if}
{#if free.length}
  <p>
    Не в меню:
    {#each free as it (it)}
      <button class="chip" draggable="true" ondragstart={(e) => ((dragging = it), e.dataTransfer?.setData('text/plain', it))} onclick={() => move(it, rows.length, 0)}
        >+ {itemTitle(it, builtins, custom)}</button
      >
    {/each}
  </p>
{/if}

<h3>Свои пункты</h3>
{#each custom as c (c.id)}
  <fieldset>
    <legend>Пункт {c.id}: {c.url !== undefined ? 'ссылка' : 'страница'}</legend>
    <label>Текст кнопки <input value={c.text} maxlength="40" oninput={(e) => editCustom(c.id, { text: e.currentTarget.value })} /></label>
    <label>Эмодзи <input class="short" value={c.emoji ?? ''} oninput={(e) => editCustom(c.id, { emoji: e.currentTarget.value.trim() })} /></label>
    <label
      >Цвет
      <select value={c.style ?? ''} onchange={(e) => editCustom(c.id, { style: e.currentTarget.value })}>
        {#each styles as s (s.id)}<option value={s.id}>{s.title}</option>{/each}
      </select>
    </label>
    {#if c.url !== undefined}
      <label>Ссылка <input value={c.url} placeholder="https://t.me/канал" oninput={(e) => editCustom(c.id, { url: e.currentTarget.value.trim() })} /></label>
    {:else}
      <label>Заголовок <input value={c.title ?? ''} maxlength="64" oninput={(e) => editCustom(c.id, { title: e.currentTarget.value })} /></label>
      <label
        >Текст страницы (разметка как в «Текстах»)
        <textarea rows="5" maxlength="3000" value={c.body ?? ''} oninput={(e) => editCustom(c.id, { body: e.currentTarget.value })}></textarea>
      </label>
    {/if}
    <button onclick={() => dropCustom(c.id)}>Удалить пункт</button>
  </fieldset>
{/each}
<div class="row">
  <button disabled={!nextCustomID(custom)} onclick={() => addCustom('url')}>+ Ссылка</button>
  <button disabled={!nextCustomID(custom)} onclick={() => addCustom('page')}>+ Страница</button>
</div>

{#if problem}<p class="err">{problem}</p>{/if}
<div class="row">
  <button disabled={busy || !dirty || !!problem} onclick={save}>Сохранить</button>
  {#if dirty}<button disabled={busy} onclick={() => ((draft.menu = undefined), (draft.custom = undefined), (hint = ''))}>Отменить правки</button>{/if}
  {#if design.menu}<button disabled={busy} onclick={reset}>Меню по умолчанию</button>{/if}
</div>
{#if error}<p class="err">{error}</p>{/if}

<style>
  .rows {
    display: grid;
    gap: 6px;
    margin-bottom: 8px;
  }
  .mrow {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    min-height: 40px;
    padding: 6px;
    border: 1px dashed var(--line);
    border-radius: 8px;
  }
  .mrow.new {
    color: var(--hint);
    align-items: center;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 4px 8px;
    border: 1px solid var(--line);
    border-radius: 6px;
    background: var(--surface);
    cursor: grab;
  }
  .mini {
    padding: 0 4px;
    font-size: 12px;
  }
  fieldset {
    display: grid;
    gap: 6px;
    margin-bottom: 8px;
  }
  .short {
    width: 4em;
  }
</style>
