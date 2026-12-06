<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { applyPreset, lookProblem, looksJSON, parseLooks, presets, styles, type Draft, type Look, type Looks } from './designView'

  let { design, draft = $bindable(), onsaved }: { design: AdminDesign; draft: Draft; onsaved: (msg: string) => void } = $props()
  let busy = $state(false)
  let error = $state('')
  let filter = $state('')
  let undo = $state<string | null>(null) // оформление до набора: «Вернуть как было»

  const saved = $derived(looksJSON(parseLooks(design.looks)))
  const looks = $derived(parseLooks(draft.buttons ?? design.looks))
  const dirty = $derived(draft.buttons !== undefined && draft.buttons !== saved)
  const problems = $derived(design.buttons.map((b) => [b.key, lookProblem(b, looks[b.key] ?? {})]).filter(([, p]) => p))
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
      await api('POST', '/settings/set', { key: 'bot.buttons', value: draft.buttons ?? saved })
      // Значки переехали из устаревшей настройки в bot.buttons: старую очищаем, иначе она снова подставит значок.
      if (design.legacy) await api('POST', '/settings/reset', { key: 'bot.button_emoji' })
      draft.buttons = undefined
      undo = null
      onsaved('Кнопки сохранены, бот применит их в течение 5 секунд')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<p class="muted">
  Эмодзи заменяет эмодзи в начале текста кнопки, «-» убирает его. Premium-эмодзи ставится по id; если Telegram не даст боту этот значок, кнопка
  покажется без него. Текст кнопок меняется в разделе «Тексты».
</p>
<div class="row">
  {#each presets as p (p.id)}<button disabled={busy} onclick={() => preset(p.looks)}>Набор «{p.title}»</button>{/each}
  {#if undo !== null}<button disabled={busy} onclick={back}>Вернуть как было</button>{/if}
</div>
<input type="search" placeholder="Найти кнопку" bind:value={filter} aria-label="Найти кнопку" />
<table class="tbl">
  <thead><tr><th>Кнопка</th><th>Эмодзи</th><th>Premium id</th><th>Цвет</th><th>Скрыть</th></tr></thead>
  <tbody>
    {#each shown as b (b.key)}
      {@const l = looks[b.key] ?? {}}
      <tr>
        <td data-label="Кнопка" title={b.key}>{b.text}</td>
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
{#each problems as [key, p] (key)}<p class="err">{key}: {p}</p>{/each}
<button disabled={busy || (!dirty && !design.legacy) || problems.length > 0} onclick={save}>Сохранить</button>
{#if dirty}<button disabled={busy} onclick={() => ((draft.buttons = undefined), (undo = null))}>Отменить правки</button>{/if}
{#if error}<p class="err">{error}</p>{/if}

<style>
  .short {
    width: 4em;
  }
  .mid {
    width: 12em;
  }
</style>
