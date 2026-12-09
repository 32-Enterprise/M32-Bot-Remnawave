<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { AdminMe, AdminMenu } from '../../lib/types.gen'
  import { isSingle, type Item, type Section } from '../menu'
  import ConfirmBar from './ConfirmBar.svelte'
  import { confirmState } from './confirms.svelte'
  import Icon from './Icon.svelte'
  import PageHeader from './PageHeader.svelte'
  import { openSearch, shell } from './shell.svelte'
  import Sidebar from './Sidebar.svelte'

  // Каркас админки: меню слева, справа лист со страницей. Сверху страницы заголовок: раздел крошкой, название
  // экрана (или своё из ScreenHead), пояснение, ожидание «Да» и действия экрана справа. До 900 точек меню прячется
  // за кнопкой в шапке и выезжает слева.
  let {
    me,
    sections,
    current,
    section,
    live,
    onlogout,
    children,
  }: {
    me: AdminMe
    sections: Section[]
    current: Item | null
    section: Section | undefined
    live: AdminMenu | null
    onlogout: () => void
    children: Snippet
  } = $props()

  const title = $derived(shell.head?.title || current?.title || '')
  const crumbs = $derived(section && !isSingle(section) ? [{ title: section.title }] : [])
  const close = () => (shell.menu = false)
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && shell.menu && close()} />

<div class="app">
  <Sidebar {me} {sections} {current} {live} {onlogout} />

  <header class="mtop">
    <button type="button" class="ib" aria-label="Меню" aria-expanded={shell.menu} onclick={() => (shell.menu = true)}><Icon name="menu" size={18} /></button>
    <span class="mark"><img src={me.icon || '/app/icon.png'} alt="" width="24" height="24" /></span>
    <b>{me.name || 'Админка'}</b>
    <span class="sp"></span>
    <button type="button" class="ib" aria-label="Найти" onclick={openSearch}><Icon name="search" size={18} /></button>
  </header>

  {#if shell.menu}
    <button type="button" class="scrim" tabindex="-1" aria-label="Закрыть меню" onclick={close}></button>
    <div class="drawer pop" role="dialog" aria-modal="true" aria-label="Меню">
      <Sidebar {me} {sections} {current} {live} {onlogout} onnavigate={close} drawer />
    </div>
  {/if}

  <div class="sheet">
    <main class="page">
      {#if title}
        <PageHeader {title} {crumbs} description={shell.head?.note ?? ''}>
          {#snippet actions()}
            <ConfirmBar state={confirmState} />
            {#if shell.actions}{@render shell.actions()}{/if}
          {/snippet}
        </PageHeader>
      {/if}
      {@render children()}
    </main>
  </div>
</div>

<style>
  .mtop {
    display: none;
  }
  .drawer {
    position: fixed;
    top: 0;
    bottom: 0;
    left: 0;
    z-index: 41;
    width: min(288px, 86vw);
    border-radius: 0;
    background: var(--bg);
  }
  @media (max-width: 900px) {
    .mtop {
      position: sticky;
      top: 0;
      z-index: 10;
      display: flex;
      align-items: center;
      gap: 8px;
      height: 56px;
      padding: 0 8px;
      border-bottom: 1px solid var(--rule-2);
      background: var(--sheet);
    }
    .mtop b {
      overflow: hidden;
      font-size: 14px;
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .mtop .mark {
      width: 24px;
      height: 24px;
    }
  }
  .sp {
    flex: 1;
  }
  .ib {
    width: 40px;
    height: 40px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--ink-2);
  }
  .ib:hover:not(:disabled) {
    background: var(--fill-1);
  }
</style>
