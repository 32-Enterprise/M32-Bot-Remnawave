<script lang="ts">
  import type { AdminMe, AdminMenu } from '../../lib/types.gen'
  import { SETTINGS, can, sectionOf, type Item, type Section } from '../menu'
  import Icon from './Icon.svelte'
  import type { IconName } from './icons'
  import NavList from './NavList.svelte'
  import { shell } from './shell.svelte'

  // Нижняя панель на телефоне: Сводка, Абоненты, Деньги, Продажи (те, на что есть право) и «Ещё» с листом всего меню.
  let { me, sections, current, live }: { me: AdminMe; sections: Section[]; current: Item | null; live: AdminMenu | null } = $props()

  const TABS: { id: string; title: string; icon: IconName }[] = [
    { id: 'overview', title: 'Сводка', icon: 'pulse' },
    { id: 'users', title: 'Абоненты', icon: 'users' },
    { id: 'money', title: 'Деньги', icon: 'rub' },
    { id: 'sales', title: 'Продажи', icon: 'tag' },
  ]

  const tabs = $derived(TABS.flatMap((t) => sections.filter((s) => s.id === t.id).map((s) => ({ ...t, href: '#/' + s.items[0]!.path }))))
  const here = $derived(current ? (sectionOf(current)?.id ?? current.id) : '')
  const inMore = $derived(!tabs.some((t) => t.id === here))
  const pending = $derived(live?.pending_payments ?? 0)
</script>

{#if shell.more}
  <button class="scrim" tabindex="-1" aria-label="Закрыть меню" onclick={() => (shell.more = false)}></button>
  <div class="pop sheet-more" role="dialog" aria-label="Всё меню">
    <NavList {sections} {current} {live} all onnavigate={() => (shell.more = false)} />
    {#if can(me, SETTINGS.perm)}
      <div class="nav set">
        <a href={'#/' + SETTINGS.path} class:on={current?.id === SETTINGS.id} onclick={() => (shell.more = false)}
          ><Icon name="sliders" /><span class="t">{SETTINGS.title}</span></a
        >
      </div>
    {/if}
  </div>
{/if}

<nav class="dock pop" aria-label="Разделы" style:grid-template-columns={`repeat(${tabs.length + 1}, minmax(0, 1fr))`}>
  {#each tabs as t (t.id)}
    <a href={t.href} class:on={!shell.more && here === t.id} aria-current={here === t.id ? 'page' : undefined} onclick={() => (shell.more = false)}
      ><Icon name={t.icon} size={20} />{t.title}{#if t.id === 'money' && pending > 0}<span class="bd">{pending}</span>{/if}</a
    >
  {/each}
  <button type="button" class:on={shell.more || inMore} aria-expanded={shell.more} onclick={() => (shell.more = !shell.more)}
    ><Icon name="list" size={20} />Ещё</button
  >
</nav>

<style>
  .dock,
  .sheet-more,
  .scrim {
    display: none;
  }
  @media (max-width: 760px) {
    .dock {
      position: fixed;
      right: 12px;
      bottom: calc(20px + var(--safe-bottom));
      left: 12px;
      z-index: 35;
      display: grid;
      height: 64px;
      padding: 0 4px;
      border-radius: 20px;
    }
    .sheet-more {
      position: fixed;
      right: 12px;
      bottom: calc(92px + var(--safe-bottom));
      left: 12px;
      z-index: 34;
      display: block;
      max-height: calc(100vh - 160px);
      padding: 8px;
      overflow-y: auto;
      border-radius: 16px;
    }
    .scrim {
      display: block;
    }
  }
  .dock a,
  .dock button {
    position: relative;
    z-index: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    min-height: 0;
    padding: 0;
    border: 0;
    background: none;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
    text-decoration: none;
  }
  .dock button:hover:not(:disabled) {
    background: none;
  }
  .dock :global(svg.i) {
    color: currentColor;
  }
  .dock .on {
    color: var(--ink);
  }
  .dock .on::before {
    content: '';
    position: absolute;
    inset: 8px 6px;
    z-index: -1;
    border-radius: 12px;
    background: var(--fill-2);
  }
  .bd {
    position: absolute;
    top: 9px;
    left: calc(50% + 6px);
    display: grid;
    place-items: center;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    border-radius: 8px;
    background: var(--warn);
    color: var(--sheet);
    font-size: 12px;
    font-weight: 600;
  }
  .set {
    margin-top: 6px;
    padding-top: 6px;
    border-top: 1px solid var(--rule-2);
  }
</style>
