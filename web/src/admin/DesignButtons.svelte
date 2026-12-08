<script lang="ts">
  import type { AdminDesign, AdminSettingProblem, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { applyPreset, looksJSON, parseLooks, presets, saveItems, styles, type Draft, type Look, type Looks } from './designView'
  import Note from './ui/Note.svelte'
  import Toolbar from './ui/Toolbar.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let {
    design,
    draft = $bindable(),
    problems,
    onsaved,
  }: { design: AdminDesign; draft: Draft; problems: AdminSettingProblem[]; onsaved: (msg: string) => void } = $props()
  let busy = $state(false)
  let error = $state('')
  let filter = $state('')
  let undo = $state<string | null>(null) // оформление до набора: «Вернуть как было»

  const saved = $derived(looksJSON(parseLooks(design.looks)))
  const looks = $derived(parseLooks(draft.buttons ?? design.looks))
  const dirty = $derived(draft.buttons !== undefined && draft.buttons !== saved)
  const shown = $derived(
    design.buttons.filter((b) => !filter || b.key.includes(filter.toLowerCase()) || b.text.toLowerCase().includes(filter.toLowerCase())),
  )

  function set(key: string, patch: Look) {
    const next: Looks = { ...looks, [key]: { ...looks[key], ...patch } }
    const raw = looksJSON(next)
    draft.buttons = raw === saved ? undefined : raw
  }

  function preset(p: Looks) {
    undo = draft.buttons ?? design.looks
    const raw = looksJSON(applyPreset(looks, p, design.buttons.map((b) => b.key)))
    draft.buttons = raw === saved ? undefined : raw
  }

  function back() {
    if (undo === null) return
    const raw = looksJSON(parseLooks(undo))
    draft.buttons = raw === saved ? undefined : raw
    undo = null
  }

  async function save() {
    busy = true
    error = ''
    try {
      // Значки переехали из устаревшей настройки в bot.buttons: старую очищаем той же правкой, иначе она снова
      // подставит значок.
      const items = saveItems({ 'bot.buttons': draft.buttons ?? saved, 'bot.button_emoji': design.legacy ? '' : undefined })
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', { items })
      draft.buttons = undefined
      undo = null
      onsaved(trackPending(res) ? 'Кнопки ждут «Да» в боте' : 'Кнопки сохранены, бот применит их в течение 5 секунд')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<p class="tab-hint">
  Эмодзи заменяет эмодзи в начале текста кнопки, «-» убирает его. Premium-эмодзи ставится по id; если Telegram не даст боту этот значок, кнопка
  покажется без него. Текст кнопок меняется в разделе «Тексты».
</p>
<Toolbar bind:q={filter} placeholder="Найти кнопку" onsearch={() => {}}>
  {#each presets as p (p.id)}<button type="button" disabled={busy} onclick={() => preset(p.looks)}>Набор «{p.title}»</button>{/each}
  {#if undo !== null}<button type="button" class="quiet" disabled={busy} onclick={back}>Вернуть как было</button>{/if}
</Toolbar>
<div class="tbox">
<table class="tbl">
  <thead><tr><th>Кнопка</th><th class="w-e">Эмодзи</th><th class="w-p">Premium id</th><th class="w-c">Цвет</th><th class="w-h">Скрыть</th></tr></thead>
  <tbody>
    {#each shown as b (b.key)}
      {@const l = looks[b.key] ?? {}}
      <tr>
        <td data-label="Кнопка" class="bt" title={b.key}>{b.text}</td>
        <td data-label="Эмодзи"><input class="short" value={l.emoji ?? ''} aria-label={`Эмодзи: ${b.key}`} oninput={(e) => set(b.key, { emoji: e.currentTarget.value.trim() })} /></td>
        <td data-label="Premium id">
          <input class="mid" value={l.icon ?? ''} disabled={b.no_icon} inputmode="numeric" aria-label={`Premium id: ${b.key}`} oninput={(e) => set(b.key, { icon: e.currentTarget.value.trim() })} />
        </td>
        <td data-label="Цвет">
          <select value={l.style ?? ''} aria-label={`Цвет: ${b.key}`} onchange={(e) => set(b.key, { style: e.currentTarget.value })}>
            {#each styles as s (s.id)}<option value={s.id}>{s.title}</option>{/each}
          </select>
        </td>
        <td data-label="Скрыть"><input type="checkbox" checked={!!l.hide} disabled={b.no_hide} aria-label={`Скрыть: ${b.key}`} onchange={(e) => set(b.key, { hide: e.currentTarget.checked })} /></td>
      </tr>
    {/each}
  </tbody>
</table>
</div>
{#each problems as p (p.key + p.code + p.text)}<Note tone="danger">{p.text}</Note>{/each}
<div class="row actions">
  <button class="primary" disabled={busy || (!dirty && !design.legacy) || problems.length > 0} onclick={save}>Сохранить кнопки</button>
  {#if dirty}<button disabled={busy} onclick={() => ((draft.buttons = undefined), (undo = null))}>Отменить правки</button>{/if}
</div>
{#if error}<p class="err" role="alert">{error}</p>{/if}

<style>
  /* Колонки по ширине полей, остаток у подписи кнопки: таблица не шире своей колонки, справа превью. */
  .tbl {
    table-layout: fixed;
  }
  .w-e {
    width: 76px;
  }
  .w-p {
    width: 150px;
  }
  .w-c {
    width: 176px;
  }
  .w-h {
    width: 72px;
  }
  .bt {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .short,
  .mid,
  select {
    width: 100%;
    min-width: 0;
  }
  .actions {
    margin-top: 16px;
  }
</style>
