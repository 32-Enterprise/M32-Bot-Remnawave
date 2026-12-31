<script lang="ts">
  // Вход в браузере: сайт показывает код, абонент открывает бота и нажимает такой же код среди трёх.
  import { onDestroy, onMount } from 'svelte'
  import { useT } from '../lib/context'
  import type { LoginStartResponse } from '../lib/types.gen'
  import { failView } from '../lib/view'
  import type { Endpoints } from './endpoints'
  import LoginEmail from './LoginEmail.svelte'
  import Logo from './ui/Logo.svelte'

  interface Props {
    ep: Pick<Endpoints, 'loginStart' | 'loginPoll'> & Partial<Pick<Endpoints, 'loginMethods' | 'emailStart' | 'emailVerify'>>
    /** Бот подтвердил вход, cookie уже стоит. */
    onDone: () => void
    /** Пауза между опросами, мс. */
    every?: number
  }
  let { ep, onDone, every = 2000 }: Props = $props()
  const t = useT()

  type Phase = 'starting' | 'waiting' | 'rejected' | 'expired' | 'failed'
  let phase = $state<Phase>('starting')
  let login = $state<LoginStartResponse | null>(null)
  /** Конец срока по часам страницы: сервер говорит, сколько секунд осталось, а часы устройства могут спешить. */
  let deadline = 0
  let failure = $state('')
  /** Поможет ли «Повторить»: отказ сервера 4xx (раздел выключен владельцем) повтором не исправить (view.retry). */
  let retry = $state(true)
  let timer: ReturnType<typeof setTimeout> | undefined
  let alive = true
  /** Способ входа: через бота или по почте. Вход по почте есть, только если сервер его включил. */
  let mode = $state<'tg' | 'email'>('tg')
  let hasEmail = $state(false)

  function pick(next: 'tg' | 'email') {
    mode = next
    if (next === 'email') {
      clearTimeout(timer) // пока абонент вводит почту, опрос бота не нужен
    } else {
      void start()
    }
  }

  async function start() {
    clearTimeout(timer)
    phase = 'starting'
    let started: LoginStartResponse
    try {
      started = await ep.loginStart()
    } catch (e) {
      const v = failView(e)
      failure = v.status === 'error' ? v.text : ''
      retry = v.status !== 'error' || v.retry !== false
      phase = 'failed'
      return
    }
    deadline = Date.now() + started.expires_in * 1000
    login = started
    phase = 'waiting'
    schedule()
  }

  function schedule() {
    timer = setTimeout(poll, every)
  }

  async function poll() {
    if (!alive || !login || phase !== 'waiting') return
    if (Date.now() > deadline) {
      phase = 'expired'
      return
    }
    try {
      const r = await ep.loginPoll(login.id)
      if (!alive) return
      if (r.state === 'confirmed') return onDone()
      if (r.state === 'rejected' || r.state === 'expired') {
        phase = r.state
        return
      }
    } catch {
      // связь моргнула: опрос продолжается, окно входа всё равно ограничено пятью минутами
    }
    schedule()
  }

  onMount(() => {
    void start()
    // Узнать, включена ли почта, не обязательно для входа: не ответили, значит только Telegram.
    ep.loginMethods?.().then(
      (m) => (hasEmail = m.email && !!ep.emailStart && !!ep.emailVerify),
      () => {},
    )
  })
  onDestroy(() => {
    alive = false
    clearTimeout(timer)
  })
</script>

<main class="login">
  <Logo size={48} />
  <h1>{$t('app.login_title')}</h1>

  {#if mode === 'email' && ep.emailStart && ep.emailVerify}
    <LoginEmail ep={{ emailStart: ep.emailStart, emailVerify: ep.emailVerify }} {onDone} />
  {:else if phase === 'starting'}
    <p class="hint" role="status">{$t('app.loading')}</p>
  {:else if phase === 'failed'}
    <p class="error" role="alert">{failure || $t('app.offline')}</p>
    {#if retry}<button class="btn wide" type="button" onclick={start}>{$t('app.retry')}</button>{/if}
  {:else if phase === 'rejected' || phase === 'expired'}
    <p class="error" role="alert">{$t(phase === 'rejected' ? 'app.login_rejected' : 'app.login_expired')}</p>
    <button class="btn wide" type="button" onclick={start}>{$t('app.login_restart')}</button>
  {:else if login}
    <ol class="steps hint">
      <li>{$t('app.login_step1')}</li>
      <li>{$t('app.login_step2')}</li>
    </ol>
    <div class="plate">
      <span class="hint">{$t('app.login_code_label')}</span>
      <span class="code num" data-testid="code">{login.code}</span>
    </div>
    <a class="btn wide" href={login.link} target="_blank" rel="noopener noreferrer">{$t('app.login_button')}</a>
    <p class="hint wait" role="status"><span class="dot" aria-hidden="true"></span>{$t('app.login_waiting')}</p>
  {/if}

  {#if hasEmail}
    <button class="btn line wide" type="button" onclick={() => pick(mode === 'tg' ? 'email' : 'tg')}>
      {$t(mode === 'tg' ? 'app.login_use_email' : 'app.login_use_tg')}
    </button>
  {/if}
</main>

<style>
  .login {
    display: flex;
    flex-direction: column;
    gap: 18px;
    max-width: 420px;
    margin: 0 auto;
    padding: max(28px, var(--safe-top)) 20px 32px;
    min-height: 100dvh;
    justify-content: center;
  }
  .steps {
    margin: 0;
    padding-left: 20px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .plate {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 22px 16px;
    border-radius: var(--radius);
    background: var(--surface);
    border: 1px solid var(--line);
  }
  .code {
    font: 700 56px/1 var(--mono);
    letter-spacing: 0.12em;
    padding-left: 0.12em;
  }
  .wait {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--accent);
    animation: pulse 1.2s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      opacity: 0.25;
    }
  }
</style>
