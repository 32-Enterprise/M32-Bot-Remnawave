<script lang="ts">
  import type { AdminSettingList, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import AppIcon from './AppIcon.svelte'
  import AppPhoto from './AppPhoto.svelte'
  import { settingNote } from './configView'
  import { appState, modeProblem, modeWords, type AppState, type Problem } from './miniappView'
  import PhoneMock from './PhoneMock.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Toggle from './ui/Toggle.svelte'

  // Раздел «Mini App»: режим бота одним переключателем (ядро включает раздел, кнопку меню и режим вместе),
  // название, полный экран, кнопка меню, иконка и фото экрана app. Справа макет телефона по несохранённым правкам.
  let st = $state<AppState | null>(null)
  let on = $state(false)
  let menu = $state(false)
  let fullscreen = $state(true)
  let name = $state('')
  let error = $state('')
  let modeErr = $state<Problem | null>(null)
  let modeNote = $state('')
  let note = $state('')
  let nameErr = $state('')
  let busy = $state(false)
  let icon = $state(0)
  let photo = $state(0)

  const words = $derived(modeWords(on))

  async function load() {
    try {
      const s = appState((await api<AdminSettingList>('GET', '/settings')).items)
      st = s
      on = s.on
      menu = s.menu
      fullscreen = s.fullscreen
      name = s.name
    } catch (e) {
      error = errText(e)
    }
  }

  async function switchMode(next: boolean) {
    if (!st) return
    modeErr = null
    modeNote = ''
    busy = true
    try {
      const res = await api<Partial<AdminSettingResult>>('POST', '/miniapp/mode', { on: next })
      if (trackPending(res)) {
        modeNote = 'Подтвердите в Telegram: до «Да» бот работает как раньше'
        on = st.on
        return
      }
      st.on = next
      if (next) st.menu = menu = true
      modeNote = next ? 'Готово: бот открывает Mini App, кнопка меню появится в течение 15 секунд' : 'Готово: бот снова отвечает кнопками'
    } catch (e) {
      modeErr = modeProblem(e)
      on = st.on
    } finally {
      busy = false
    }
  }

  async function set(key: string, value: string): Promise<string> {
    const res = await api<AdminSettingResult>('POST', '/settings/set', { key, value })
    trackPending(res)
    return settingNote(res)
  }

  async function setFlag(key: 'app.miniapp' | 'app.fullscreen', value: boolean) {
    if (!st) return
    note = ''
    error = ''
    try {
      note = await set(key, String(value))
      if (key === 'app.miniapp') st.menu = value
      else st.fullscreen = value
    } catch (e) {
      error = errText(e)
      menu = st.menu
      fullscreen = st.fullscreen
    }
  }

  async function saveName(ev: SubmitEvent) {
    ev.preventDefault()
    if (!st) return
    nameErr = ''
    note = ''
    busy = true
    try {
      note = await set('app.name', name.trim())
      st.name = name.trim()
    } catch (e) {
      nameErr = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Mini App" note="Как абонент открывает кабинет в Telegram: режим бота, название, иконка и вид." />

{#if error}<Note tone="danger">{error}</Note>{/if}

{#if st}
  <div class="layout">
    <div class="controls">
      <section class="mode" class:on>
        <label class="mode-switch">
          <span class="mode-text">
            <span class="mode-label">Бот работает через Mini App</span>
            <span class="mode-state" role="status">{words.title}</span>
          </span>
          <input type="checkbox" role="switch" bind:checked={on} disabled={busy} onchange={() => switchMode(on)} />
          <span class="big-track" aria-hidden="true"></span>
        </label>
        <p class="mode-note">{words.note}</p>
        {#if modeErr}
          <Note tone="danger">{modeErr.text}{modeErr.hint ? `. ${modeErr.hint}` : ''}</Note>
        {/if}
        {#if modeNote}<p class="ok">{modeNote}</p>{/if}
      </section>

      <section class="box">
        <h2>Название и вид</h2>
        <form class="name-row" onsubmit={saveName}>
          <Field label="Название" id="app-name" hint="В шапке Mini App, на кнопке «Открыть» и под иконкой на телефоне, до 45 знаков">
            <input id="app-name" maxlength="45" autocomplete="off" bind:value={name} />
          </Field>
          <button class="primary" disabled={busy || name.trim() === st.name}>Сохранить</button>
        </form>
        {#if nameErr}<p class="err">{nameErr}</p>{/if}
        <Toggle
          bind:checked={menu}
          label="Кнопка меню бота открывает Mini App"
          hint="Выключено: кнопка меню показывает список команд. Меняется в боте в течение 15 секунд"
          onchange={(v) => setFlag('app.miniapp', v)}
        />
        <Toggle
          bind:checked={fullscreen}
          label="На весь экран на телефоне"
          hint={st.hints['app.fullscreen'] ?? 'Нужен Telegram с Bot API 8.0. Выключено или компьютер: Mini App только разворачивается'}
          onchange={(v) => setFlag('app.fullscreen', v)}
        />
        {#if note}<p class="ok">{note}</p>{/if}
      </section>

      <AppIcon name={name} bind:version={icon} />
      <AppPhoto bind:version={photo} />
    </div>

    <aside class="preview">
      <PhoneMock {name} {on} {menu} {icon} {photo} />
    </aside>
  </div>
{/if}

<style>
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 492px);
    gap: 28px;
    align-items: start;
  }
  .preview {
    position: sticky;
    top: 76px;
  }
  /* Главный переключатель: отдельный блок, во включённом режиме подложка цветом акцента. */
  .mode {
    margin-bottom: 16px;
    padding: 22px;
    border: 1px solid var(--line);
    border-radius: var(--radius);
    background: var(--surface);
    transition:
      background 0.2s ease,
      border-color 0.2s ease;
  }
  .mode.on {
    border-color: color-mix(in srgb, var(--accent) 45%, var(--line));
    background: color-mix(in srgb, var(--accent) 7%, var(--surface));
  }
  .mode-switch {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    cursor: pointer;
  }
  .mode-text {
    display: grid;
    gap: 4px;
  }
  .mode-label {
    font-size: 18px;
    font-weight: 650;
    letter-spacing: -0.01em;
  }
  .mode-state {
    color: var(--hint);
    font-weight: 500;
  }
  .mode.on .mode-state {
    color: var(--accent);
  }
  .mode-switch input {
    position: absolute;
    width: 1px;
    height: 1px;
    opacity: 0;
  }
  .big-track {
    flex: none;
    position: relative;
    width: 60px;
    height: 34px;
    border-radius: 999px;
    background: var(--line);
    transition: background 0.2s ease;
  }
  .big-track::after {
    content: '';
    position: absolute;
    top: 3px;
    left: 3px;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: var(--surface);
    box-shadow: 0 1px 2px color-mix(in srgb, var(--text) 25%, transparent);
    transition: transform 0.2s ease;
  }
  input:checked + .big-track {
    background: var(--accent);
  }
  input:checked + .big-track::after {
    transform: translateX(26px);
  }
  input:focus-visible + .big-track {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  input:disabled + .big-track {
    opacity: 0.6;
  }
  .mode-note {
    max-width: 60ch;
    margin: 14px 0 0;
    color: var(--hint);
  }
  .name-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 12px;
    align-items: start;
    margin-bottom: 8px;
  }
  .name-row button {
    margin-top: 27px;
  }
  @media (max-width: 1180px) {
    .layout {
      grid-template-columns: minmax(0, 1fr);
    }
    .preview {
      position: static;
    }
  }
</style>
