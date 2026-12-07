<script lang="ts">
  import { onMount } from 'svelte'
  import { session, loadMe, logout } from './session.svelte'
  import { groupOf, menuGroups, visible } from './menu'
  import Login from './Login.svelte'
  import { screens } from './screens'
  import ConfirmBar from './ui/ConfirmBar.svelte'
  import Sidebar from './ui/Sidebar.svelte'
  import { confirms, confirmState, RELOAD } from './ui/confirms.svelte'

  let hash = $state(location.hash)
  let fail = $state('')
  let open = $state(false) // меню на телефоне
  let reload = $state(0) // после «Да» экран монтируется заново и перечитывает данные

  onMount(() => {
    loadMe().catch(() => (fail = 'Не получилось связаться с сервером'))
    const onHash = () => {
      hash = location.hash
      open = false
    }
    const onReload = () => reload++
    addEventListener('hashchange', onHash)
    addEventListener(RELOAD, onReload)
    return () => {
      removeEventListener('hashchange', onHash)
      removeEventListener(RELOAD, onReload)
    }
  })

  // Заявки «Да», созданные до перезагрузки страницы, видны сразу после входа.
  $effect(() => {
    if (!session.me) return
    void confirms.start()
    return () => confirms.stop()
  })

  async function out() {
    confirms.stop()
    await logout()
  }

  const parts = $derived(hash.replace(/^#\/?/, '').split('/').filter(Boolean))
  const menu = $derived(session.me ? visible(session.me) : [])
  const groups = $derived(session.me ? menuGroups(session.me) : [])
  const current = $derived(parts[0] ?? menu[0]?.id ?? '')
  const section = $derived(menu.find((s) => s.id === current))
  const Screen = $derived(section ? screens[current] : undefined)
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && (open = false)} />

{#if fail}
  <main class="center"><p class="err">{fail}</p></main>
{:else if !session.loaded}
  <main class="center"><p class="muted">Загрузка…</p></main>
{:else if !session.me}
  <div class="login-page"><Login /></div>
{:else}
  <div class="shell" class:open>
    <Sidebar {groups} {current} onnavigate={() => (open = false)} onlogout={out} />
    <button class="scrim" tabindex="-1" aria-label="Закрыть меню" onclick={() => (open = false)}></button>
    <div class="page">
      <header class="top">
        <button class="menu-btn" aria-controls="side-menu" aria-expanded={open} onclick={() => (open = !open)}>
          <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M2 4h12M2 8h12M2 12h12" /></svg>
          Меню
        </button>
        <div class="crumbs">
          {#if section && groupOf(section.id)}<span class="muted">{groupOf(section.id)}</span><span class="muted" aria-hidden="true">/</span>{/if}
          <span>{section?.title ?? ''}</span>
        </div>
        <ConfirmBar state={confirmState} />
      </header>
      <main>
        {#key reload}
          {#if Screen}
            <Screen arg={parts[1] ?? ''} />
          {:else}
            <p class="muted">Выберите раздел.</p>
          {/if}
        {/key}
      </main>
    </div>
  </div>
{/if}
