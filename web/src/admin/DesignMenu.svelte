<script lang="ts">
  import type { AdminDesign, AdminSettingProblem, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import {
    customJSON,
    itemTitle,
    menuJSON,
    moveItem,
    nextCustomID,
    parseCustom,
    parseMenu,
    resetMenuItems,
    saveItems,
    styles,
    type Custom,
    type Draft,
  } from './designView'
  import DangerZone from './ui/DangerZone.svelte'
  import Note from './ui/Note.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let {
    design,
    draft = $bindable(),
    problems,
    onsaved,
  }: { design: AdminDesign; draft: Draft; problems: AdminSettingProblem[]; onsaved: (msg: string) => void } = $props()
  let busy = $state(false)
  let error = $state('')
  let hint = $state('')
  let dragging = $state('')
  let asking = $state(false) // «Меню по умолчанию» ждёт подтверждения

  const lim = $derived(design.limits)
  const rows = $derived(parseMenu(draft.menu ?? design.menu, design.default_menu))
  const custom = $derived(parseCustom(draft.custom ?? design.custom))
  const builtins = $derived(Object.fromEntries(design.items.map((i) => [i.id, i.text])))
  const used = $derived(new Set(rows.flat()))
  const free = $derived([...design.items.map((i) => i.id), ...custom.map((c) => `c:${c.id}`)].filter((it) => !used.has(it)))
  const dirty = $derived(draft.menu !== undefined || draft.custom !== undefined)
  const canAdd = $derived(nextCustomID(custom, lim.custom) > 0)

  function setRows(next: string[][]) {
    draft.menu = menuJSON(next)
  }

  function setCustom(next: Custom[]) {
    draft.custom = customJSON(next)
  }

  function move(item: string, to: number, at: number) {
    const res = moveItem(rows, item, to, at, lim.menu_in_row)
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
    const id = nextCustomID(custom, lim.custom)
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

  // write пишет меню и свои пункты одной правкой: сервер принимает обе настройки или ни одной.
  async function write(items: { key: string; value: string }[], done: string) {
    busy = true
    error = ''
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', { items })
      draft.menu = undefined
      draft.custom = undefined
      asking = false
      onsaved(trackPending(res) ? 'Меню ждёт «Да» в боте' : done)
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  const save = () => write(saveItems({ 'bot.menu': draft.menu, 'bot.custom': draft.custom }), 'Меню сохранено, бот применит его в течение 5 секунд')
  const reset = () => write(resetMenuItems(), 'Меню как по умолчанию, свои пункты убраны')
</script>

<p class="tab-hint">
  Перетащите кнопку в другой ряд или на место. В ряду до {lim.menu_in_row} кнопок, рядов до {lim.menu_rows}. Пункт, который абоненту сейчас
  не положен (пробный уже брал, раздел выключен), бот пропустит.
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
          <button class="mini" title="В ряд выше" aria-label="В ряд выше" disabled={i === 0} onclick={() => move(it, i - 1, rows[i - 1]?.length ?? 0)}>↑</button>
          <button class="mini" title="В ряд ниже" aria-label="В ряд ниже" onclick={() => move(it, i + 1, 0)}>↓</button>
          <button class="mini" title="Левее" aria-label="Левее" disabled={j === 0} onclick={() => move(it, i, j - 1)}>←</button>
          <button class="mini" title="Убрать из меню" aria-label="Убрать из меню" onclick={() => remove(it)}>×</button>
        </span>
      {/each}
    </div>
  {/each}
  <div class="mrow new" role="list" ondragover={(e) => e.preventDefault()} ondrop={(e) => drop(e, rows.length, 0)}>Перетащите сюда для нового ряда</div>
</div>
{#if hint}<p class="err" role="alert">{hint}</p>{/if}
{#if free.length}
  <div class="free">
    <span class="muted">Не в меню:</span>
    {#each free as it (it)}
      <button class="chip" draggable="true" ondragstart={(e) => ((dragging = it), e.dataTransfer?.setData('text/plain', it))} onclick={() => move(it, rows.length, 0)}
        >+ {itemTitle(it, builtins, custom)}</button
      >
    {/each}
  </div>
{/if}

<h2>Свои пункты</h2>
<p class="muted">Ссылка на канал или сайт либо своя страница с текстом. До {lim.custom} пунктов.</p>
{#each custom as c (c.id)}
  <section class="box">
    <h3>Пункт {c.id}: {c.url !== undefined ? 'ссылка' : 'страница'}</h3>
    <div class="form2">
      <div class="field">
        <label for={`ct-${c.id}`}>Текст кнопки</label>
        <input id={`ct-${c.id}`} value={c.text} maxlength={lim.custom_text} oninput={(e) => editCustom(c.id, { text: e.currentTarget.value })} />
      </div>
      <div class="field">
        <label for={`ce-${c.id}`}>Эмодзи</label>
        <input id={`ce-${c.id}`} value={c.emoji ?? ''} oninput={(e) => editCustom(c.id, { emoji: e.currentTarget.value.trim() })} />
      </div>
      <div class="field">
        <label for={`cs-${c.id}`}>Цвет</label>
        <select id={`cs-${c.id}`} value={c.style ?? ''} onchange={(e) => editCustom(c.id, { style: e.currentTarget.value })}>
          {#each styles as s (s.id)}<option value={s.id}>{s.title}</option>{/each}
        </select>
      </div>
      {#if c.url !== undefined}
        <div class="field">
          <label for={`cu-${c.id}`}>Ссылка</label>
          <input id={`cu-${c.id}`} value={c.url} maxlength={lim.custom_url} placeholder="https://t.me/канал" oninput={(e) => editCustom(c.id, { url: e.currentTarget.value.trim() })} />
        </div>
      {:else}
        <div class="field">
          <label for={`cti-${c.id}`}>Заголовок</label>
          <input id={`cti-${c.id}`} value={c.title ?? ''} maxlength={lim.page_title} oninput={(e) => editCustom(c.id, { title: e.currentTarget.value })} />
        </div>
        <div class="field wide">
          <label for={`cb-${c.id}`}>Текст страницы</label>
          <textarea id={`cb-${c.id}`} rows="5" maxlength={lim.page_body} value={c.body ?? ''} oninput={(e) => editCustom(c.id, { body: e.currentTarget.value })}></textarea>
          <small>Разметка как в «Текстах»</small>
        </div>
      {/if}
    </div>
    <div class="row"><button class="quiet" onclick={() => dropCustom(c.id)}>Удалить пункт</button></div>
  </section>
{/each}
<div class="row">
  <button disabled={!canAdd} onclick={() => addCustom('url')}>+ Ссылка</button>
  <button disabled={!canAdd} onclick={() => addCustom('page')}>+ Страница</button>
</div>

{#each problems as p (p.key + p.code + p.text)}<Note tone="danger">{p.text}</Note>{/each}
<div class="row actions">
  <button class="primary" disabled={busy || !dirty || problems.length > 0} onclick={save}>Сохранить меню</button>
  {#if dirty}<button disabled={busy} onclick={() => ((draft.menu = undefined), (draft.custom = undefined), (hint = ''))}>Отменить правки</button>{/if}
</div>
{#if error}<p class="err" role="alert">{error}</p>{/if}

{#if design.menu || design.custom}
  <DangerZone title="Меню по умолчанию" note="Раскладка вернётся к меню бота, свои пункты удалятся.">
    {#if asking}
      <button class="danger" disabled={busy} onclick={reset}>Да, вернуть</button>
      <button disabled={busy} onclick={() => (asking = false)}>Отмена</button>
    {:else}
      <button class="danger" disabled={busy} onclick={() => (asking = true)}>Вернуть меню по умолчанию</button>
    {/if}
  </DangerZone>
{/if}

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
    min-height: 44px;
    padding: 6px;
    border: 1px dashed var(--line);
    border-radius: var(--radius-sm);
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
    border-radius: var(--radius-sm);
    background: var(--surface);
    cursor: grab;
  }
  .mini {
    min-height: 24px;
    padding: 0 6px;
    border: 0;
    background: none;
    color: var(--hint);
  }
  .free {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    margin: 12px 0;
  }
  h2 {
    margin-top: 28px;
  }
  .actions {
    margin-top: 16px;
  }
</style>
