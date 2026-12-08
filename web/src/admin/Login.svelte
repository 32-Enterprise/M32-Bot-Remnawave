<script lang="ts">
  import { api, errText } from './api'
  import { runLogin } from './loginFlow'
  import { loadMe } from './session.svelte'
  import Field from './ui/Field.svelte'
  import Note from './ui/Note.svelte'

  // Вход: Telegram ID и пароль, потом подтверждение кнопкой с кодом в Telegram. Карточка по центру, как у
  // остальных экранов: нейтральная, цвет бренда только у кнопки «Войти».

  let tg = $state('')
  let password = $state('')
  let code = $state('')
  let error = $state('')
  let busy = $state(false)

  async function submit(e: Event) {
    e.preventDefault()
    error = ''
    code = ''
    const id = Number(tg)
    if (!Number.isSafeInteger(id) || id <= 0 || !password) {
      error = 'Введите Telegram ID и пароль'
      return
    }
    busy = true
    try {
      const res = await runLogin(api, id, password, (c) => (code = c))
      if (res === 'ok') await loadMe()
      else error = res === 'denied' ? 'Вход отклонён в Telegram' : 'Время на подтверждение вышло'
    } catch (err) {
      error = errText(err)
    } finally {
      busy = false
      password = ''
      code = ''
    }
  }
</script>

<main>
  <section class="card">
    <header>
      <span class="mark" aria-hidden="true"><svg viewBox="0 0 24 24" width="18" height="18"><path d="M7 11V8a5 5 0 0 1 10 0v3" /><rect x="5" y="11" width="14" height="10" rx="2" /></svg></span>
      <h1>Вход в админку</h1>
      <p>Telegram ID и пароль. Вход подтверждается кнопкой в Telegram.</p>
    </header>
    {#if code}
      <div class="confirm" role="status">
        <p>В Telegram пришло сообщение о входе. Нажмите кнопку с этим кодом:</p>
        <div class="login-code">{code}</div>
        <p class="wait"><span class="dot" aria-hidden="true"></span>Ждём подтверждения</p>
      </div>
    {:else}
      <form onsubmit={submit}>
        <Field label="Telegram ID" id="tg"><input id="tg" inputmode="numeric" autocomplete="username" bind:value={tg} /></Field>
        <Field label="Пароль" id="pw"><input id="pw" type="password" autocomplete="current-password" bind:value={password} /></Field>
        <button class="primary" disabled={busy}>Войти</button>
      </form>
    {/if}
    {#if error}<Note tone="danger">{error}</Note>{/if}
  </section>
</main>

<style>
  main {
    display: grid;
    place-items: center;
    min-height: 100vh;
    padding: 24px 16px;
  }
  .card {
    width: min(380px, 100%);
    padding: 28px 28px 24px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
  }
  header {
    margin-bottom: 20px;
  }
  .mark {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    margin-bottom: 16px;
    border-radius: var(--r-s);
    background: var(--n3);
    color: var(--ink-2);
  }
  .mark svg {
    fill: none;
    stroke: currentColor;
    stroke-width: 1.6;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  h1 {
    margin: 0;
    font-size: 20px;
    font-weight: 600;
  }
  header p {
    margin: 4px 0 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  form {
    display: grid;
    gap: 14px;
  }
  form :global(.field) {
    margin: 0;
  }
  form input {
    width: 100%;
  }
  form button {
    width: 100%;
    min-height: 36px;
    margin-top: 4px;
  }
  .confirm p {
    margin: 0;
    font-size: 14px;
  }
  .login-code {
    margin: 16px 0;
    padding: 14px 0;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-s);
    background: var(--n2);
    font-family: var(--code);
  }
  .wait {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-3);
  }
  .confirm .wait {
    font-size: 13px;
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--warn);
    animation: pulse 1.6s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      opacity: 0.35;
    }
  }
  .card :global(.note) {
    margin: 16px 0 0;
  }
</style>
