<script lang="ts">
  import { onMount } from 'svelte'
  import { session, loadMe, logout } from './session.svelte'
  import { SETTINGS, can, menuFor, route, sectionOf } from './menu'
  import { menuLive, refreshMenu, resetMenu } from './menuState.svelte'
  import Login from './Login.svelte'
  import { screens } from './screens'
  import Search from './Search.svelte'
  import AppShell from './ui/AppShell.svelte'
  import { openSearch } from './ui/shell.svelte'
  import { confirms, RELOAD } from './ui/confirms.svelte'

  let hash = $state(location.hash)
  let fail = $state('')
  let reload = $state(0) // после «Да» экран монтируется заново и перечитывает данные

  onMount(() => {
    loadMe().catch(() => (fail = 'Не получилось связаться с сервером'))
    const onHash = () => (hash = location.hash)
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
    resetMenu()
    await logout()
  }

  const me = $derived(session.me)
  const sections = $derived(me ? menuFor(me) : [])
  const where = $derived(me ? route(hash, me) : null)
  const current = $derived(where && 'item' in where ? where.item : null)
  const arg = $derived(where && 'item' in where ? where.arg : '')
  const section = $derived(current ? sectionOf(current) : undefined)
  const Screen = $derived(current ? screens[current.id] : undefined)

  // Старый адрес и адрес раздела заменяются новым без нового шага истории: «назад» не возвращает на старый.
  $effect(() => {
    if (where && 'redirect' in where) location.replace(where.redirect)
  })

  // Состояние меню при каждом переходе, не чаще раза в 15 секунд.
  $effect(() => {
    if (current) void refreshMenu()
  })

  function keys(e: KeyboardEvent) {
    if (!me || !(e.metaKey || e.ctrlKey) || e.altKey) return
    if (e.key === 'k' || e.key === 'K' || e.code === 'KeyK') {
      e.preventDefault()
      openSearch()
    } else if (e.key === ',' && can(me, SETTINGS.perm)) {
      e.preventDefault()
      location.hash = '#/' + SETTINGS.path
    }
  }
</script>

<svelte:window onkeydown={keys} />

{#if fail}
  <main class="center"><p class="err">{fail}</p></main>
{:else if !session.loaded}
  <main class="center"><p class="muted">Загрузка…</p></main>
{:else if !me}
  <div class="login-page"><Login /></div>
{:else}
  <AppShell {me} {sections} {current} {section} live={menuLive.data} onlogout={out}>
    {#key reload}
      {#if Screen && current}
        <Screen {arg} />
      {:else if where && 'none' in where}
        <p class="muted">Нет разделов, открытых вашими правами. Попросите владельца выдать права в «Команде».</p>
      {/if}
    {/key}
  </AppShell>
  <Search />
{/if}
