<script lang="ts">
  import type { AdminGateLink, AdminSetting, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { gateNote } from './settingsView'
  import { trackPending } from './ui/confirms.svelte'
  import Note from './ui/Note.svelte'

  // «Опасные действия» в конце группы «Система»: смена токена бота и ссылки входа в админку. Токен Telegram
  // проверяет сразу, смена идёт после «Да» владельца в боте (POST /bot/token); ссылку входа меняет POST /gate/rotate.
  let { token }: { token: AdminSetting | null } = $props()

  let editing = $state(false)
  let value = $state('')
  let tokenNote = $state('')
  let tokenErr = $state('')
  let gate = $state<AdminGateLink | null>(null)
  let gateErr = $state('')
  let busy = $state(false)

  async function changeToken(e: SubmitEvent) {
    e.preventDefault()
    tokenErr = ''
    tokenNote = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', '/bot/token', { token: value.trim() })
      trackPending(res)
      value = ''
      editing = false
      tokenNote = 'Telegram принял токен. Подтвердите смену в боте: после «Да» бот переедет на новый токен'
    } catch (err) {
      tokenErr = errText(err)
    } finally {
      busy = false
    }
  }

  async function rotateGate() {
    gateErr = ''
    busy = true
    try {
      gate = await api<AdminGateLink>('POST', '/gate/rotate', {})
    } catch (err) {
      gateErr = errText(err)
    } finally {
      busy = false
    }
  }
</script>

<section class="dz" id="set-danger" aria-labelledby="danger-h">
  <h3 id="danger-h">Опасные действия</h3>

  <div class="dr">
    <div class="txt">
      <span class="tt"><b>Сменить токен бота</b><code>bot.token</code></span>
      <span class="ds"
        >{token?.value ? `Сейчас токен из админки ${token.value}.` : 'Сейчас токен из .env на сервере.'} Telegram проверит новый сразу, смена после
        «Да» владельца, неверный не сохранится</span
      >
    </div>
    {#if !editing}<button type="button" class="danger sm" onclick={() => (editing = true)}>Сменить токен</button>{/if}
    {#if editing}
      <form class="edit" onsubmit={changeToken}>
        <!-- svelte-ignore a11y_autofocus -->
        <input type="password" autofocus aria-label="Новый токен" placeholder="123456:AA…" autocomplete="off" bind:value />
        <button type="button" class="quiet sm" onclick={() => (editing = false)}>Отмена</button>
        <button class="danger sm" disabled={busy || !value.trim()}>Проверить и сменить</button>
      </form>
    {/if}
    {#if tokenErr}<p class="msg err" role="alert">{tokenErr}</p>{/if}
    {#if tokenNote}<p class="msg ok" role="status">{tokenNote}</p>{/if}
  </div>

  <div class="dr">
    <div class="txt">
      <span class="tt"><b>Сменить ссылку входа в админку</b></span>
      <span class="ds">Старая ссылка перестанет открывать админку, помощникам понадобится новая. Потеряли ссылку: пришлите боту /admin в личке</span>
    </div>
    <button type="button" class="danger sm" disabled={busy} onclick={rotateGate}>Сменить ссылку</button>
    {#if gateErr}<p class="msg err" role="alert">{gateErr}</p>{/if}
    {#if gate}
      <div class="msg">
        <Note tone={gate.on ? 'warn' : 'info'}>{gateNote(gate)}</Note>
        {#if gate.on}<input class="link" readonly aria-label="Новая ссылка входа" value={gate.url} onfocus={(e) => e.currentTarget.select()} />{/if}
      </div>
    {/if}
  </div>
</section>

<style>
  .dz {
    margin-top: 20px;
    border: 1px solid color-mix(in srgb, var(--danger) 45%, var(--rule));
    border-radius: var(--r-m);
    overflow: hidden;
  }
  h3 {
    margin: 0;
    padding: 12px 16px;
    background: var(--soft-danger);
    color: var(--danger-fg);
    font-size: 13px;
    font-weight: 600;
  }
  .dr {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 8px 24px;
    min-height: 56px;
    padding: 9px 16px;
    border-top: 1px solid color-mix(in srgb, var(--danger) 22%, var(--rule-2));
  }
  .txt {
    display: grid;
    min-width: 0;
  }
  .tt {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  .tt b {
    font-size: 14px;
    font-weight: 500;
  }
  .tt code {
    color: var(--ink-3);
    font: 400 12px var(--code);
  }
  .ds {
    margin-top: 1px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .sm {
    min-height: 26px;
    padding: 0 9px;
  }
  .edit {
    display: flex;
    flex-wrap: wrap;
    grid-column: 1 / -1;
    gap: 8px;
  }
  .edit input {
    flex: 1 1 260px;
    max-width: 420px;
    font-family: var(--code);
  }
  .msg {
    grid-column: 1 / -1;
    margin: 0;
    font-size: 12px;
  }
  .link {
    width: 100%;
    margin-top: 8px;
    font-family: var(--code);
    font-size: 13px;
  }
  @media (max-width: 640px) {
    .dr {
      grid-template-columns: minmax(0, 1fr);
      padding-inline: 14px;
    }
    .dr > button {
      justify-self: start;
    }
  }
</style>
