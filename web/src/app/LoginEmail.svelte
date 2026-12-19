<script lang="ts">
  // Вход по почте: адрес, затем код из письма. Cookie сессии ставит сервер, когда код верный.
  import { useT } from '../lib/context'
  import { ApiError } from '../lib/api'
  import type { Endpoints } from './endpoints'

  interface Props {
    ep: Pick<Endpoints, 'emailStart' | 'emailVerify'>
    /** Код верный, cookie уже стоит. */
    onDone: () => void
  }
  let { ep, onDone }: Props = $props()
  const t = useT()

  let step = $state<'address' | 'code'>('address')
  let email = $state('')
  let code = $state('')
  let busy = $state(false)
  let failure = $state('')

  /** Язык страницы уходит на сервер: на нём напишется письмо и заведётся новый аккаунт. */
  const lang = () => (typeof navigator === 'undefined' ? 'ru' : navigator.language.slice(0, 2).toLowerCase())

  async function send(e: Event) {
    e.preventDefault()
    if (busy) return
    busy = true
    failure = ''
    try {
      await ep.emailStart(email.trim(), lang())
      step = 'code'
      code = ''
    } catch (err) {
      failure = err instanceof ApiError ? err.message : $t('app.offline')
    } finally {
      busy = false
    }
  }

  async function verify(e: Event) {
    e.preventDefault()
    if (busy) return
    busy = true
    failure = ''
    try {
      await ep.emailVerify(email.trim(), code.trim(), lang())
      onDone()
    } catch (err) {
      failure = err instanceof ApiError ? err.message : $t('app.offline')
    } finally {
      busy = false
    }
  }

  function back() {
    step = 'address'
    failure = ''
  }
</script>

{#if step === 'address'}
  <form class="stack" onsubmit={send}>
    <label class="stack">
      <span class="hint">{$t('app.email_label')}</span>
      <input class="field" type="email" inputmode="email" autocomplete="email" autocapitalize="off" spellcheck="false" maxlength="254" required bind:value={email} />
    </label>
    <button class="btn wide" type="submit" disabled={busy || email.trim() === ''}>{$t('app.email_send')}</button>
    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
  </form>
{:else}
  <form class="stack" onsubmit={verify}>
    <p class="hint" role="status">{$t('app.email_sent', { email: email.trim() })}</p>
    <label class="stack">
      <span class="hint">{$t('app.email_code_label')}</span>
      <input class="field code" inputmode="numeric" autocomplete="one-time-code" pattern="[0-9]*" maxlength="6" required bind:value={code} />
    </label>
    <button class="btn wide" type="submit" disabled={busy || code.trim().length !== 6}>{$t('app.email_confirm')}</button>
    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
    <button class="btn quiet wide" type="button" onclick={back}>{$t('app.email_other')}</button>
  </form>
{/if}

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .code {
    font: 700 28px/1 var(--mono);
    letter-spacing: 0.3em;
    text-align: center;
  }
</style>
