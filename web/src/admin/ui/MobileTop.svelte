<script lang="ts">
  import type { AdminMe } from '../../lib/types.gen'
  import Icon from './Icon.svelte'
  import MeMenu from './MeMenu.svelte'
  import { openSearch, whoOf } from './shell.svelte'

  // Шапка на телефоне: знак админки, поиск по всему и кто вошёл с меню темы и выхода.
  let { me, onlogout }: { me: AdminMe; onlogout: () => void } = $props()

  let menu = $state(false)
  const who = $derived(whoOf(me))
</script>

<header class="mtop">
  <span class="mark"><img src="/app/icon.png" alt="" width="26" height="26" /></span>
  <b>{me.name || 'Админка'}</b>
  <span class="sp"></span>
  <button type="button" class="ib" aria-label="Найти или сделать" onclick={openSearch}><Icon name="search" size={18} /></button>
  <span class="me">
    <button type="button" class="ib" aria-label="Тема и выход" aria-expanded={menu} onclick={() => (menu = !menu)}
      ><span class="av v3" aria-hidden="true">{who.letter}</span></button
    >
    {#if menu}<MeMenu place="down" onclose={() => (menu = false)} {onlogout} />{/if}
  </span>
</header>

<style>
  .mtop {
    display: none;
  }
  @media (max-width: 760px) {
    .mtop {
      position: sticky;
      top: 0;
      z-index: 10;
      display: flex;
      align-items: center;
      gap: 10px;
      height: 56px;
      padding: 0 8px 0 16px;
      border-bottom: 1px solid var(--rule-2);
      background: var(--sheet);
    }
  }
  .mtop b {
    font-size: 14px;
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .sp {
    flex: 1;
  }
  .me {
    position: relative;
  }
  .ib {
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: var(--r-l);
    background: none;
    color: var(--ink-2);
  }
  .ib:hover:not(:disabled) {
    background: var(--fill-1);
  }
  .ib .av {
    width: 32px;
    height: 32px;
  }
</style>
