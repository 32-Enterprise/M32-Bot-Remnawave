<script lang="ts">
  import type { AdminSettingResult } from '../lib/types.gen'
  import { api } from './api'
  import { settingNote } from './configView'
  import { STYLES, styleProblem, styleTitle, type AdminStyle, type Problem } from './miniappView'
  import { trackPending } from './ui/confirms.svelte'
  import Icon from './ui/Icon.svelte'

  // Строка «Вид» раздела «Mini App»: виды кабинета с подписью из STYLES, сохранённый отмечен. Сетка делит ширину
  // на столько карточек, сколько видов: четвёртый вид встанет в ряд рядом с «Карта», «Кошелёк», «Свет». Выбор сразу меняет телефон
  // и ничего не пишет; «Сохранить» (и ⌘↵) пишет app.style тем же /settings/set, что и строки «Настроек»: права
  // и журнал в ядре. «Отмена» и Esc возвращают сохранённый вид. Без права менять настройки виды только смотрят.
  // Где телефон под настройками (узкий экран), кнопка «Как увидит абонент» ведёт к нему. «Свой» без источника
  // сервер не сохраняет (E7050): отказ словами с подсказкой, что сделать.
  let {
    saved = $bindable(),
    picked = $bindable(),
    canSave,
    onpreview,
  }: { saved: AdminStyle; picked: AdminStyle; canSave: boolean; onpreview?: () => void } = $props()

  let busy = $state(false)
  let error = $state<Problem | null>(null)
  let note = $state('')

  const dirty = $derived(picked !== saved)

  function pick(name: AdminStyle) {
    picked = name
    error = null
    note = ''
  }

  function cancel() {
    picked = saved
    error = null
  }

  async function save() {
    if (!dirty || busy || !canSave) return
    busy = true
    error = null
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set', { key: 'app.style', value: picked })
      note = settingNote(res)
      if (trackPending(res)) picked = saved // до «Да» у абонентов прежний вид
      else saved = picked
    } catch (e) {
      error = styleProblem(e)
    } finally {
      busy = false
    }
  }

  function keys(e: KeyboardEvent) {
    if (e.key === 'Escape' && dirty) {
      e.preventDefault()
      cancel()
    } else if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault()
      void save()
    }
  }
</script>

<!-- Esc и ⌘↵ ловятся со всей строки, как у правки в «Настройках»: фокус в ней на выборе вида или кнопках. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="look" class:edit={dirty} onkeydown={keys}>
  <div class="l">
    <b id="look-label">Вид</b>
    <small>Как выглядит кабинет у абонента. Выбор сразу виден на телефоне, абонентам уходит после «Сохранить»</small>
  </div>
  <div class="opts" role="radiogroup" aria-labelledby="look-label">
    {#each STYLES as s (s.name)}
      <label class="opt" class:on={picked === s.name}>
        <input type="radio" name="app-style" value={s.name} checked={picked === s.name} onchange={() => pick(s.name)} />
        <span class="t"><b>{s.title}</b>{#if s.name === saved}<span class="now">у абонентов</span>{/if}</span>
        <small>{s.note}</small>
      </label>
    {/each}
  </div>
  {#if onpreview}<button type="button" class="quiet see" onclick={onpreview}>Как увидит абонент<Icon name="chevd" size={14} /></button>{/if}
  {#if dirty && canSave}
    <div class="savebar">
      <span class="grow"><Icon name="eye" size={14} />Абоненты увидят вид «{styleTitle(picked)}» при следующем открытии</span>
      <button type="button" class="quiet" onclick={cancel}>Отмена</button>
      <button type="button" class="primary" disabled={busy} onclick={save}>Сохранить<span class="kbd" aria-hidden="true">⌘↵</span></button>
    </div>
  {/if}
  {#if error}<p class="msg err" role="alert"><b>{error.text}</b>{#if error.hint}<span>{error.hint}</span>{/if}</p>{/if}
  {#if note}<p class="msg ok" role="status">{note}</p>{/if}
</div>

<style>
  .look {
    padding: 14px 0;
    border-bottom: 1px solid var(--rule-2);
  }
  .l b {
    display: block;
    font-size: 14px;
    font-weight: 500;
  }
  .l small {
    display: block;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .opts {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
    gap: 8px;
    margin-top: 12px;
  }
  .opt {
    position: relative;
    display: grid;
    align-content: start;
    gap: 4px;
    padding: 10px 12px 12px;
    border: 1px solid var(--rule);
    border-radius: var(--r-m);
    cursor: pointer;
  }
  .opt:hover {
    background: var(--fill-1);
  }
  .opt.on {
    border-color: var(--text);
    box-shadow: 0 0 0 1px var(--text);
  }
  .opt:has(input:focus-visible) {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }
  .opt input {
    position: absolute;
    width: 1px;
    height: 1px;
    opacity: 0;
  }
  .t {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 8px;
  }
  .t b {
    font-size: 14px;
    font-weight: 500;
  }
  .now {
    padding: 0 6px;
    border-radius: var(--r-xs);
    background: var(--fill-2);
    color: var(--ink-3-fill);
    font-size: 12px;
  }
  .opt small {
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.4;
  }
  .savebar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
    padding: 10px 12px;
    border-radius: var(--r-m);
    background: var(--fill-1);
    color: var(--ink-3-fill);
    font-size: 12px;
  }
  .grow {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 6px;
    min-width: 200px;
  }
  .savebar button {
    min-height: 26px;
    padding: 0 9px;
  }
  .kbd {
    height: 17px;
    margin-right: -4px;
    border-color: color-mix(in srgb, var(--accent-text) 40%, transparent);
    background: none;
    color: inherit;
  }
  .msg {
    margin: 10px 0 0;
    font-size: 12px;
  }
  .msg b {
    font-weight: 600;
  }
  .msg span {
    display: block;
    margin-top: 2px;
    color: var(--ink-2);
  }
  .see {
    display: none;
    margin: 10px 0 0 -9px;
    padding: 0 9px;
    min-height: 30px;
  }
  @media (max-width: 1180px) {
    .see {
      display: inline-flex;
    }
  }
  /* На телефоне текст плашки строкой, обе кнопки рядом под ним. */
  @media (max-width: 640px) {
    .opts {
      grid-template-columns: minmax(0, 1fr);
    }
    .grow {
      flex-basis: 100%;
    }
  }
</style>
