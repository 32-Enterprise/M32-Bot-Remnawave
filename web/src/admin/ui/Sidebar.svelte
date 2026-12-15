<script lang="ts">
  import type { AdminMe, AdminMenu } from '../../lib/types.gen'
  import { SETTINGS, can, type Item, type Section } from '../menu'
  import Icon from './Icon.svelte'
  import MeMenu from './MeMenu.svelte'
  import NavList from './NavList.svelte'
  import { modKey, openSearch, whoOf } from './shell.svelte'

  // Меню слева на подложке с лёгким оттенком бренда: знак, название сервиса и бот, поиск ⌘K, разделы, внизу «Настройки» и кто вошёл
  // с темой и выходом. На телефоне то же меню выезжает слева (drawer), переход по пункту его закрывает.
  let {
    me,
    sections,
    current,
    live,
    onlogout,
    onnavigate,
    drawer = false,
  }: {
    me: AdminMe
    sections: Section[]
    current: Item | null
    live: AdminMenu | null
    onlogout: () => void
    onnavigate?: () => void
    drawer?: boolean
  } = $props()

  let menu = $state(false)
  const who = $derived(whoOf(me))
  const mod = modKey()
</script>

<aside class="side" class:drawer>
  <div class="ws">
    <span class="mark"><img src={me.icon || '/app/icon.png'} alt="" width="28" height="28" /></span>
    <span class="ws-t"><b>{me.name || 'Админка'}</b><small>{me.bot ? '@' + me.bot : location.host}</small></span>
  </div>
  <button type="button" class="find" onclick={openSearch}
    ><Icon name="search" size={14} /><span class="t">Найти</span><span class="kbd">{mod}K</span></button
  >
  <nav aria-label="Разделы"><NavList {sections} {current} {live} {onnavigate} /></nav>
  <div class="foot">
    {#if can(me, SETTINGS.perm)}
      <nav class="nav" aria-label="Настройки">
        <a
          href={'#/' + SETTINGS.path}
          class:on={current?.id === SETTINGS.id}
          aria-current={current?.id === SETTINGS.id ? 'page' : undefined}
          onclick={onnavigate}><Icon name="sliders" /><span class="t">{SETTINGS.title}</span><span class="kbd">{mod},</span></a
        >
      </nav>
    {/if}
    <div class="me">
      <span class="av" aria-hidden="true">{who.letter}</span>
      <span class="me-t"><b>{who.name}</b><small>{who.note}</small></span>
      <button type="button" class="more" aria-label="Тема и выход" aria-expanded={menu} onclick={() => (menu = !menu)}><Icon name="more" /></button>
      {#if menu}<MeMenu onclose={() => (menu = false)} {onlogout} />{/if}
    </div>
  </div>
</aside>

<style>
  .side {
    position: sticky;
    top: 0;
    display: flex;
    flex-direction: column;
    min-width: 0;
    height: 100vh;
    padding: 12px;
    border-right: 1px solid var(--rule-2);
    background: var(--side);
    overflow-y: auto;
  }
  .side.drawer {
    position: static;
    height: 100%;
    border-right: 0;
  }
  .ws {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 6px;
  }
  .mark {
    width: 28px;
    height: 28px;
  }
  .ws-t {
    min-width: 0;
  }
  .ws-t b {
    display: block;
    overflow: hidden;
    font-size: 14px;
    font-weight: 600;
    line-height: 1.25;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ws-t small {
    display: block;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.3;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .find {
    justify-content: flex-start;
    gap: 8px;
    width: 100%;
    margin: 14px 0 12px;
    padding: 0 6px 0 10px;
    border-color: var(--rule-2);
    background: var(--sheet);
    color: var(--ink-3);
    font-weight: 400;
  }
  .find:hover:not(:disabled) {
    background: var(--sheet);
    color: var(--ink-2);
  }
  .find .t {
    flex: 1;
    text-align: left;
  }
  .find .kbd {
    border: 0;
    background: var(--n3);
    color: var(--ink-3-fill);
  }
  .foot {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin-top: auto;
    padding-top: 16px;
  }
  .foot .kbd {
    margin-left: auto;
    border: 0;
    background: none;
    color: var(--ink-3);
  }
  .foot .on .kbd {
    color: inherit;
  }
  .me {
    position: relative;
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
    padding: 10px 2px 0 6px;
    border-top: 1px solid var(--rule-2);
  }
  .me .av {
    width: 32px;
    height: 32px;
    font-size: 13px;
  }
  .me-t {
    flex: 1;
    min-width: 0;
  }
  .me-t b {
    display: block;
    font-size: 13px;
    font-weight: 500;
    line-height: 1.25;
  }
  .me-t small {
    display: block;
    color: var(--ink-3);
    font-size: 12px;
  }
  .more {
    width: 32px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--ink-3);
  }
  .more:hover:not(:disabled) {
    background: var(--fill-1);
  }
  @media (max-width: 900px) {
    .side:not(.drawer) {
      display: none;
    }
  }
</style>
