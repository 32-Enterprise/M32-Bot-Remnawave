<script lang="ts">
  import { onMount } from 'svelte'
  import { errText } from './api'
  import { session, loadMe, logout } from './session.svelte'
  import { SETTINGS, can, menuFor, partsOf, place, route, sectionOf } from './menu'
  import { menuLive, refreshMenu, resetMenu } from './menuState.svelte'
  import Login from './Login.svelte'
  import { screens } from './screens'
  import Search from './Search.svelte'
  import AppShell from './ui/AppShell.svelte'
  import Note from './ui/Note.svelte'
  import { openSearch } from './ui/shell.svelte'
  import { confirms, RELOAD } from './ui/confirms.svelte'

  let hash = $state(location.hash)
  let fail = $state('')
  let outFail = $state('') // выход не прошёл: сообщение над экраном, админка остаётся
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

  // Выход не дошёл до сервера: сессия там может быть ещё открыта, поэтому админка остаётся на месте с сообщением
  // над экраном, и «Выйти» можно нажать снова.
  async function out() {
    outFail = ''
    try {
      await logout()
    } catch (e) {
      outFail = `Не получилось выйти: ${errText(e)}. Нажмите «Выйти» ещё раз`
      return
    }
    confirms.stop()
    resetMenu()
  }

  const me = $derived(session.me)
  const sections = $derived(me ? menuFor(me) : [])
  const where = $derived(me ? route(hash, me) : null)
  const current = $derived(where && 'item' in where ? where.item : null)
  const arg = $derived(where && 'item' in where ? where.arg : '')
  const section = $derived(current ? sectionOf(current) : undefined)
  const Screen = $derived(current ? screens[current.id] : undefined)

  // Вход по ссылке без адреса экрана. Владельцу, пока первая настройка показывается, вместо первого экрана открывается
  // она: число шагов отдаёт /menu, его ждём до перехода. Решается один раз, при входе.
  let bare = !partsOf(location.hash).length

  // Старый адрес и адрес раздела заменяются новым без нового шага истории: «назад» не возвращает на старый.
  $effect(() => {
    if (!where || !('redirect' in where)) return
    const to = where.redirect
    if (bare && me?.owner && !partsOf(hash).length) {
      bare = false
      void refreshMenu().then(() => location.replace(menuLive.data?.setup_left ? place('setup') : to))
      return
    }
    location.replace(to)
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
    {#if outFail}<Note tone="danger">{outFail}</Note>{/if}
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
