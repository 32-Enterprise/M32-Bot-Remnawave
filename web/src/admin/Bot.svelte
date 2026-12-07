<script lang="ts">
  import type { AdminGateLink, AdminSettingList, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { botState, formChanges, gateNote, MODES, modeProblem, type BotForm, type BotState, type Problem } from './botView'
  import { settingNote } from './configView'
  import AppIcon from './AppIcon.svelte'
  import DangerZone from './ui/DangerZone.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Toggle from './ui/Toggle.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let st = $state<BotState | null>(null)
  let form = $state<BotForm>({ name: '', contact: '', apps: '' })
  let mode = $state('text')
  let miniapp = $state(false)
  let error = $state('')
  let modeErr = $state<Problem | null>(null)
  let modeNote = $state('')
  let formNote = $state('')
  let formErr = $state('')
  let token = $state('')
  let tokenNote = $state('')
  let tokenErr = $state('')
  let gate = $state<AdminGateLink | null>(null)
  let gateErr = $state('')
  let busy = $state(false)

  const changes = $derived(st ? formChanges(form, st.form) : [])

  async function load() {
    try {
      const s = botState((await api<AdminSettingList>('GET', '/settings')).items)
      st = s
      form = { ...s.form }
      mode = s.mode
      miniapp = s.miniapp
    } catch (e) {
      error = errText(e)
    }
  }

  async function set(key: string, value: string): Promise<AdminSettingResult> {
    const res = await api<AdminSettingResult>('POST', '/settings/set', { key, value })
    trackPending(res)
    return res
  }

  async function pickMode(next: string) {
    if (!st || next === st.mode) return
    modeErr = null
    modeNote = ''
    try {
      modeNote = settingNote(await set('bot.mode', next))
      st.mode = next
    } catch (e) {
      modeErr = modeProblem(e)
      mode = st.mode
    }
  }

  async function setMiniapp(on: boolean) {
    if (!st) return
    modeErr = null
    modeNote = ''
    try {
      modeNote = settingNote(await set('app.miniapp', String(on)))
      st.miniapp = on
    } catch (e) {
      modeErr = modeProblem(e)
      miniapp = st.miniapp
    }
  }

  async function saveForm(ev: SubmitEvent) {
    ev.preventDefault()
    if (!st || !changes.length) return
    formErr = ''
    formNote = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', { items: changes })
      formNote = settingNote(res)
      if (!trackPending(res)) st.form = { ...form }
    } catch (e) {
      formErr = errText(e)
    } finally {
      busy = false
    }
  }

  async function changeToken(ev: SubmitEvent) {
    ev.preventDefault()
    tokenErr = ''
    tokenNote = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', '/bot/token', { token: token.trim() })
      trackPending(res)
      token = ''
      tokenNote = 'Telegram принял токен. Подтвердите смену в боте: после «Да» бот переедет на новый токен'
    } catch (e) {
      tokenErr = errText(e)
    } finally {
      busy = false
    }
  }

  async function rotateGate() {
    gateErr = ''
    busy = true
    try {
      gate = await api<AdminGateLink>('POST', '/gate/rotate', {})
    } catch (e) {
      gateErr = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Бот" note="Как абонент пользуется ботом, как бот называется и куда писать в поддержку." />

{#if error}<p class="err">{error}</p>{/if}

{#if st}
  <section class="box">
    <h2 class="first">Режим</h2>
    <div class="modes" role="radiogroup" aria-label="Режим бота">
      {#each MODES as m (m.id)}
        <label class="mode" class:on={mode === m.id}>
          <input type="radio" name="bot-mode" value={m.id} bind:group={mode} onchange={() => pickMode(m.id)} />
          <span class="mode-title">{m.title}</span>
          <small>{m.note}</small>
        </label>
      {/each}
    </div>
    <Toggle
      bind:checked={miniapp}
      label="Кнопка меню бота открывает Mini App"
      hint="Выключено: кнопка меню показывает список команд. Меняется в боте в течение 15 секунд"
      onchange={setMiniapp}
    />
    {#if modeErr}
      <Note tone="danger">
        {modeErr.text}. {modeErr.hint}
        {#if modeErr.href}<a href={modeErr.href}>{modeErr.link}</a>{/if}
      </Note>
    {/if}
    {#if modeNote}<p class="ok">{modeNote}</p>{/if}
  </section>

  <section class="box">
    <h2 class="first">Название и поддержка</h2>
    <form class="form2" onsubmit={saveForm}>
      <Field label="Название" id="bot-name" hint="Под иконкой кабинета на телефоне и в заголовке Mini App, до 45 знаков">
        <input id="bot-name" maxlength="45" autocomplete="off" bind:value={form.name} />
      </Field>
      <Field label="Контакт поддержки" id="bot-contact" hint="@имя или ссылка. Пусто: текст без контакта">
        <input id="bot-contact" placeholder="@support" autocomplete="off" bind:value={form.contact} />
      </Field>
      <Field label="Приложения подключения" id="bot-apps" wide hint={st.hints['connect.apps'] ?? ''}>
        <input id="bot-apps" placeholder="happ,v2raytun" autocomplete="off" bind:value={form.apps} />
      </Field>
      <div class="field wide">
        <div class="row">
          <button class="primary" disabled={busy || !changes.length}>Сохранить</button>
          {#if formNote}<span class="ok">{formNote}</span>{/if}
        </div>
        {#if formErr}<p class="err">{formErr}</p>{/if}
      </div>
    </form>
  </section>

  <AppIcon name={st.form.name} />

  <section class="box">
    <h2 class="first">Токен бота</h2>
    <p class="muted">
      {st.token ? `Сейчас токен из админки ${st.token}.` : 'Сейчас токен из .env на сервере.'}
      Новый токен Telegram проверит сразу, смена пойдёт после «Да» в боте. Неверный токен не сохранится.
    </p>
    <form class="row" onsubmit={changeToken}>
      <input type="password" aria-label="Новый токен" placeholder="123456:AA…" autocomplete="off" bind:value={token} />
      <button disabled={busy || !token.trim()}>Сменить токен</button>
    </form>
    {#if tokenErr}<p class="err">{tokenErr}</p>{/if}
    {#if tokenNote}<p class="ok">{tokenNote}</p>{/if}
  </section>

  <section class="box">
    <h2 class="first">Вход в админку</h2>
    <p class="muted">Админка открывается только по секретной ссылке. Потеряли её: пришлите боту /admin в личке, он пришлёт ссылку владельцу.</p>
    {#if gate}
      <Note tone={gate.on ? 'warn' : 'info'}>{gateNote(gate)}</Note>
      {#if gate.on}<input class="link" readonly aria-label="Новая ссылка входа" value={gate.url} onfocus={(e) => e.currentTarget.select()} />{/if}
    {/if}
  </section>

  <DangerZone title="Сменить ссылку входа" note="Старая ссылка перестанет открывать админку, остальным админам нужна будет новая.">
    <button class="danger" disabled={busy} onclick={rotateGate}>Сменить ссылку</button>
    {#if gateErr}<span class="err">{gateErr}</span>{/if}
  </DangerZone>
{/if}

<style>
  h2.first {
    margin-top: 0;
  }
  .modes {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 8px;
    margin-bottom: 8px;
  }
  .mode {
    position: relative;
    display: grid;
    gap: 2px;
    padding: 12px 14px;
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .mode.on {
    border-color: var(--accent);
    box-shadow: inset 0 0 0 1px var(--accent);
  }
  .mode:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .mode input {
    position: absolute;
    opacity: 0;
  }
  .mode-title {
    font-weight: 600;
  }
  .mode small {
    color: var(--hint);
    font-size: 13px;
  }
  .link {
    width: 100%;
    font-family: var(--mono);
    font-size: 13px;
  }
</style>
