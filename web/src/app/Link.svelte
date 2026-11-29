<script lang="ts">
  // Вход и аккаунт: привязать почту (код из письма) или Telegram (ссылка в бота и «Да, это я» там).
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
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

  const checkTg = () => run(() => me.refresh())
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
        <p>{$t('app.link_tg_set')}</p>
      {:else if link}
        <p class="hint" role="status">{$t('app.link_tg_wait')}</p>
        <button class="btn wide" type="button" onclick={() => link && openChat(tg, win, link.link)}>{$t('app.link_tg_open')}</button>
        <button class="btn soft wide" type="button" disabled={busy} onclick={checkTg}>{$t('app.link_tg_check')}</button>
      {:else}
        <p class="hint">{$t('app.link_tg_none')}</p>
        <button class="btn wide" type="button" disabled={busy} onclick={startTg}>{$t('app.link_tg_button')}</button>
      {/if}
    </section>

    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
  {/if}
</Screen>

<style>
  h2 {
    margin: 0;
    font-size: 16px;
  }
  .code {
    font: 700 28px/1 var(--mono);
    letter-spacing: 0.3em;
    text-align: center;
  }
</style>
