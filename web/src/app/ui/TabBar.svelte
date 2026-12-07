<script lang="ts">
  // Нижняя панель вкладок над нижним отступом. У активной вкладки акцентная метка сверху.
  import { useT } from '../../lib/context'
  import { haptic } from '../../lib/telegram'
  import { useApp } from '../context'
  import Icon from './Icon.svelte'
  import { goTab, tabOf, visibleTabs, type Tab } from './tabs'

  interface Props {
    features: string[]
    /** Вкладки вида по порядку. */
    tabs: Tab[]
  }
  let { features, tabs }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
  const path = router.path
  const active = $derived(tabOf($path, tabs))

  function open(to: string) {
    haptic(tg, 'light')
    goTab(router, $path, to)
  }
</script>

<nav class="tabbar" aria-label={$t('app.tabs')}>
  {#each visibleTabs(features, tabs) as tab (tab.to)}
    <button class="tab" class:on={active === tab.to} type="button" aria-current={active === tab.to ? 'page' : undefined} onclick={() => open(tab.to)}>
      <Icon name={tab.icon} size={24} stroke={active === tab.to ? 2.1 : 1.8} />
      <span>{$t(tab.key)}</span>
    </button>
  {/each}
</nav>

<style>
  .tabbar {
    position: fixed;
    z-index: 10;
    left: 50%;
    bottom: 0;
    transform: translateX(-50%);
    display: flex;
    width: 100%;
    max-width: var(--app-width);
    padding: 0 max(8px, var(--safe-left)) var(--safe-bottom) max(8px, var(--safe-right));
    background: var(--surface);
    box-shadow: inset 0 1px 0 var(--line);
  }
  .tab {
    appearance: none;
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    height: var(--tabbar-h);
    padding: 10px 0 0;
    border: 0;
    background: transparent;
    color: var(--hint);
    font: 600 11.5px/1.1 var(--font);
    letter-spacing: 0.01em;
    cursor: pointer;
    touch-action: manipulation;
    transition: color 0.15s ease;
  }
  .tab::before {
    content: '';
    position: absolute;
    top: 0;
    left: 50%;
    width: 22px;
    height: 3px;
    margin-left: -11px;
    border-radius: 0 0 3px 3px;
    background: var(--accent);
    transform: scaleX(0);
    transition: transform 0.18s ease;
  }
  .tab.on {
    color: var(--text);
  }
  .tab.on::before {
    transform: scaleX(1);
  }
  .tab:active {
    color: var(--text);
  }
  .tab:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -4px;
  }
</style>
