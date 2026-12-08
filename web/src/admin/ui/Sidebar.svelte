<script lang="ts">
  import type { AdminMe, AdminMenu } from '../../lib/types.gen'
  import { SETTINGS, can, type Item, type Section } from '../menu'
  import Icon from './Icon.svelte'
  import MeMenu from './MeMenu.svelte'
  import NavList from './NavList.svelte'
  import { modKey, openSearch, whoOf } from './shell.svelte'

  // Боковое меню на подложке: знак и адрес админки, поиск по всему, разделы по задачам, внизу «Настройки»
  // и кто вошёл с меню темы и выхода. На телефоне его место занимают шапка и нижняя панель.
  let {
    me,
    sections,
    current,
    live,
    onlogout,
  }: { me: AdminMe; sections: Section[]; current: Item | null; live: AdminMenu | null; onlogout: () => void } = $props()

  let menu = $state(false)
  const who = $derived(whoOf(me))
  const mod = modKey()
</script>

<aside class="side">
  <div class="ws">
    <span class="mark"><img src="/app/icon.png" alt="" width="26" height="26" /></span>
    <span class="ws-t"><b>{me.name || 'Админка'}</b><small>{me.bot ? '@' + me.bot : location.host}</small></span>
  </div>
  <button type="button" class="find" onclick={openSearch}
    ><Icon name="search" size={14} /><span class="t">Найти или сделать</span><span class="kbd">{mod}K</span></button
  >
  <nav aria-label="Разделы"><NavList {sections} {current} {live} /></nav>
  <div class="foot">
    {#if can(me, SETTINGS.perm)}
      <nav class="nav" aria-label="Настройки">
        <a href={'#/' + SETTINGS.path} class:on={current?.id === SETTINGS.id} aria-current={current?.id === SETTINGS.id ? 'page' : undefined}
          ><Icon name="sliders" /><span class="t">{SETTINGS.title}</span><span class="kbd">{mod},</span></a
        >
      </nav>
    {/if}
    <div class="me">
      <span class="av md v3" aria-hidden="true">{who.letter}</span>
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
    padding: 10px 8px 10px 10px;
    overflow-y: auto;
  }
  .ws {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 44px;
    padding: 0 8px;
  }
  .ws-t {
    min-width: 0;
  }
  .ws-t b {
    display: block;
    font-size: 14px;
    font-weight: 600;
    line-height: 1.2;
    letter-spacing: -0.01em;
  }
  .ws-t small {
    display: block;
    overflow: hidden;
    color: var(--ink-3);
    font: 400 12px/1.3 var(--code);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .find {
    justify-content: flex-start;
    gap: 8px;
    width: 100%;
    height: 32px;
    margin: 6px 0 12px;
    padding: 0 6px 0 10px;
    border: 1px solid var(--rule-2);
    background: var(--fill-1);
    color: var(--ink-3-fill);
    font-weight: 400;
  }
  .find:hover:not(:disabled) {
    background: var(--fill-2);
    color: var(--ink-2);
  }
  .find .t {
    flex: 1;
    text-align: left;
  }
  .foot {
    display: flex;
    flex-direction: column;
    gap: 1px;
    margin-top: auto;
    padding-top: 12px;
  }
  .foot .kbd {
    margin-left: auto;
  }
  .me {
    position: relative;
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 6px;
    padding: 8px 0 0 8px;
    border-top: 1px solid var(--rule-2);
  }
  .me .av {
    width: 32px;
    height: 32px;
  }
  .me-t {
    flex: 1;
    min-width: 0;
  }
  .me-t b {
    display: block;
    font-size: 13px;
    font-weight: 500;
    line-height: 1.2;
  }
  .me-t small {
    display: block;
    color: var(--ink-3);
    font-size: 12px;
  }
  .more {
    width: 30px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--ink-3);
  }
  .more:hover:not(:disabled) {
    background: var(--fill-1);
  }
  @media (max-width: 760px) {
    .side {
      display: none;
    }
  }
</style>
