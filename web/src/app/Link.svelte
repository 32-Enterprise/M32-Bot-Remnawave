<script lang="ts">
  // Вход и аккаунт: привязать почту (код из письма) или Telegram (ссылка в бота и «Да, это я» там).
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
  import { dateTime } from '../lib/texts'
  import type { LinkTgResponse } from '../lib/types.gen'
  import { useApp } from './context'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { ep, tg, win } = app
  const me = app.me

  let step = $state<'address' | 'code' | 'done'>('address')
  let email = $state('')
  let code = $state('')
  let busy = $state(false)
  let failure = $state('')
  let link = $state<LinkTgResponse | null>(null)

  async function run(fn: () => Promise<void>) {
    if (busy) return
    busy = true
    failure = ''
    try {
      await fn()
    } catch (err) {
      failure = err instanceof ApiError ? err.message : $t('app.offline')
    } finally {
      busy = false
    }
  }

  const sendCode = (e: Event) => {
    e.preventDefault()
    return run(async () => {
      await ep.linkEmailStart(email.trim())
      step = 'code'
      code = ''
    })
  }

  const confirmCode = (e: Event) => {
    e.preventDefault()
    return run(async () => {
      await ep.linkEmailVerify(email.trim(), code.trim())
      step = 'done'
      await me.refresh()
    })
  }

  const startTg = () =>
    run(async () => {
      link = await ep.linkTg()
    })

  const undoTg = () =>
    run(async () => {
      await ep.unlinkTg()
      await me.refresh()
    })

  const checkTg = () => run(() => me.refresh())

  const setNotifyMail = (on: boolean) =>
    run(async () => {
      await ep.notifyMail(on)
      await me.refresh()
    })

  const setSubscription = (on: boolean) =>
    run(async () => {
      await ep.mailSubscription(on)
      await me.refresh()
    })
</script>

<Screen title={$t('app.link_title')}>
  {#if $me.status === 'ready'}
    {@const m = $me.data}
    <section class="card stack">
      <h2>{$t('app.link_email_title')}</h2>
      {#if m.email}
        <p>{step === 'done' ? $t('app.link_email_done') : $t('app.link_email_set', { email: m.email })}</p>
      {:else if !m.email_on}
        <p class="hint">{$t('app.link_email_none')}</p>
      {:else if step === 'address'}
        <p class="hint">{$t('app.link_email_none')}</p>
        <form class="stack" onsubmit={sendCode}>
          <label class="stack">
            <span class="hint">{$t('app.email_label')}</span>
            <input class="field" type="email" inputmode="email" autocomplete="email" autocapitalize="off" spellcheck="false" maxlength="254" required bind:value={email} />
          </label>
          <button class="btn wide" type="submit" disabled={busy || email.trim() === ''}>{$t('app.email_send')}</button>
        </form>
      {:else}
        <form class="stack" onsubmit={confirmCode}>
          <p class="hint" role="status">{$t('app.email_sent', { email: email.trim() })}</p>
          <label class="stack">
            <span class="hint">{$t('app.email_code_label')}</span>
            <input class="field code" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]*" maxlength="6" required bind:value={code} />
          </label>
          <button class="btn wide" type="submit" disabled={busy || code.trim().length !== 6}>{$t('app.link_email_confirm')}</button>
          <button class="btn quiet wide" type="button" onclick={() => (step = 'address')}>{$t('app.email_other')}</button>
        </form>
      {/if}
    </section>

    <section class="card stack">
      <h2>{$t('app.link_tg_title')}</h2>
      {#if m.has_telegram}
        <p>{m.telegram_name ? $t('app.link_tg_named', { name: m.telegram_name }) : $t('app.link_tg_set')}</p>
        {#if m.unlink_until}
          <p class="hint" role="status">{$t('app.link_tg_undo_hint', { time: dateTime(m.unlink_until, m.lang) })}</p>
          <button class="btn danger wide" type="button" disabled={busy} onclick={undoTg}>{$t('app.link_tg_undo')}</button>
        {/if}
      {:else if link}
        <p class="hint" role="status">{$t('app.link_tg_wait')}</p>
        <button class="btn wide" type="button" onclick={() => link && openChat(tg, win, link.link)}>{$t('app.link_tg_open')}</button>
        <button class="btn soft wide" type="button" disabled={busy} onclick={checkTg}>{$t('app.link_tg_check')}</button>
      {:else}
        <p class="hint">{$t('app.link_tg_none')}</p>
        <button class="btn wide" type="button" disabled={busy} onclick={startTg}>{$t('app.link_tg_button')}</button>
      {/if}
    </section>

    {#if m.email}
      <section class="card stack">
        <h2>{$t('app.link_mail_title')}</h2>
        {#if m.has_telegram}
          <label class="check">
            <input type="checkbox" checked={m.notify_mail} disabled={busy} onchange={(e) => setNotifyMail(e.currentTarget.checked)} />
            <span>{$t('app.link_mail_copy')}</span>
          </label>
        {/if}
        {#if m.mail_off}
          <p class="hint">{$t('app.link_mail_off')}</p>
          <button class="btn soft wide" type="button" disabled={busy} onclick={() => setSubscription(true)}>{$t('app.link_mail_on')}</button>
        {:else}
          <button class="btn quiet wide" type="button" disabled={busy} onclick={() => setSubscription(false)}>{$t('app.link_mail_unsub')}</button>
        {/if}
      </section>
    {/if}

    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
  {/if}
</Screen>

<style>
  h2 {
    margin: 0;
    font-size: 16px;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .code {
    font: 700 28px/1 var(--mono);
    letter-spacing: 0.3em;
    text-align: center;
  }
</style>
