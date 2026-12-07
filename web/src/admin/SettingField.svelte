<script lang="ts">
  import type { AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { settingInput, settingNote, type SettingView } from './configView'
  import Field from './ui/Field.svelte'
  import Money from './ui/Money.svelte'
  import Toggle from './ui/Toggle.svelte'
  import { trackPending } from './ui/confirms.svelte'

  // Строка «Настроек»: подпись из описания, ключ мелко, поле по типу (рубли, переключатель, текст).
  let { s, onsaved }: { s: SettingView; onsaved: () => void } = $props()

  const id = $derived('set-' + s.key)
  let text = $state('')
  let kop = $state<number | null>(null)
  let on = $state(false)
  let note = $state('')
  let error = $state('')
  let busy = $state(false)

  $effect(() => {
    text = s.input
    kop = s.isMoney && s.input !== '' ? Number(s.input) : null
    on = s.input === 'true'
  })

  const value = $derived(settingInput(s, s.isMoney ? kop : text))
  const dirty = $derived(value !== null && value !== s.input && !(s.secret && text === ''))

  async function send(path: 'set' | 'reset', v?: string) {
    error = ''
    note = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', `/settings/${path}`, path === 'set' ? { key: s.key, value: v } : { key: s.key })
      note = settingNote(res, s.restart)
      if (!trackPending(res)) onsaved()
      else if (s.isBool) on = s.input === 'true' // до «Да» действует старое значение
    } catch (e) {
      error = errText(e)
      if (s.isBool) on = s.input === 'true'
    } finally {
      busy = false
    }
  }

  function save(ev: SubmitEvent) {
    ev.preventDefault()
    if (dirty && value !== null) void send('set', value)
  }
</script>

<form class="setting" onsubmit={save}>
  <div class="setting-main">
    {#if s.isBool}
      <Toggle bind:checked={on} label={s.label} hint={s.hint} disabled={busy} onchange={(v) => send('set', String(v))} />
    {:else if s.isMoney}
      <Money bind:kop label={s.label} {id} hint={s.hint} />
    {:else}
      <Field label={s.label} {id} hint={s.hint}>
        <input
          {id}
          type={s.inputType}
          placeholder={s.placeholder}
          autocomplete="off"
          bind:value={text}
        />
      </Field>
    {/if}
    <p class="meta">
      <code>{s.key}</code>
      {#if s.changed}<span>изменено, по умолчанию {s.def || 'пусто'}</span>{/if}
      {#if s.needsYes}<span>через «Да» в боте</span>{/if}
      {#if s.restart}<span>применится после перезапуска</span>{/if}
    </p>
    {#if error}<p class="err">{error}</p>{/if}
    {#if note}<p class="ok">{note}</p>{/if}
  </div>
  <div class="setting-actions">
    {#if !s.isBool}<button class="primary" disabled={busy || !dirty}>Сохранить</button>{/if}
    {#if s.changed}<button type="button" class="quiet" disabled={busy} onclick={() => send('reset')}>По умолчанию</button>{/if}
  </div>
</form>

<style>
  .setting {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 8px 20px;
    align-items: end;
    padding: 14px 0;
    border-top: 1px solid var(--line);
  }
  .setting:first-of-type {
    border-top: 0;
    padding-top: 0;
  }
  .setting-main {
    max-width: 560px;
  }
  .meta {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin: 6px 0 0;
    color: var(--hint);
    font-size: 12px;
  }
  code {
    font-family: var(--mono);
    font-size: 11px;
  }
  .setting-actions {
    display: flex;
    gap: 8px;
    padding-bottom: 22px;
  }
  @media (max-width: 640px) {
    .setting {
      grid-template-columns: minmax(0, 1fr);
    }
    .setting-actions {
      padding-bottom: 0;
    }
  }
</style>
