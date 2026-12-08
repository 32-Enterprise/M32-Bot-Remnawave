<script lang="ts">
  import { THEMES, chooseTheme, theme, type ThemeChoice } from '../theme.svelte'
  import Icon from './Icon.svelte'
  import type { IconName } from './icons'

  // Меню владельца: тема админки и выход. Всплывает над листом, закрывается щелчком мимо и Esc.
  let { onlogout, onclose, place = 'up' }: { onlogout: () => void; onclose: () => void; place?: 'up' | 'down' } = $props()

  const icons: Record<ThemeChoice, IconName> = { dark: 'moon', light: 'sun', system: 'laptop' }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<button class="catch" tabindex="-1" aria-label="Закрыть меню" onclick={onclose}></button>
<div class="pop me-pop {place}" role="dialog" aria-label="Тема и выход">
  <div class="lbl">Тема</div>
  <div class="themes" role="radiogroup" aria-label="Тема">
    {#each THEMES as t (t.id)}
      <button
        type="button"
        role="radio"
        aria-checked={theme.choice === t.id}
        class:on={theme.choice === t.id}
        onclick={() => chooseTheme(window, t.id)}><Icon name={icons[t.id]} size={14} />{t.title}</button
      >
    {/each}
  </div>
  <button type="button" class="out" onclick={onlogout}><Icon name="out" size={14} />Выйти</button>
</div>

<style>
  .catch {
    position: fixed;
    inset: 0;
    z-index: 40;
    min-height: 0;
    padding: 0;
    border: 0;
    border-radius: 0;
    background: transparent;
    cursor: default;
  }
  .catch:hover:not(:disabled) {
    background: transparent;
  }
  .me-pop {
    position: absolute;
    z-index: 41;
    width: 232px;
    padding: 6px;
  }
  .me-pop.up {
    bottom: calc(100% + 6px);
    left: 0;
  }
  .me-pop.down {
    top: calc(100% + 6px);
    right: 0;
  }
  .lbl {
    padding: 6px 8px 4px;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .themes {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }
  .themes button,
  .out {
    justify-content: flex-start;
    gap: 10px;
    width: 100%;
    min-height: 30px;
    padding: 0 8px;
    border: 0;
    background: none;
    color: var(--ink-2);
    font-weight: 400;
  }
  .themes button:hover:not(:disabled),
  .out:hover:not(:disabled) {
    background: var(--fill-1);
    color: var(--ink);
  }
  .themes button.on {
    background: var(--fill-2);
    color: var(--ink);
    font-weight: 500;
  }
  .themes button.on :global(svg.i) {
    color: var(--ink);
  }
  .out {
    margin-top: 6px;
    border-top: 1px solid var(--rule-2);
    border-radius: 0 0 var(--r-s) var(--r-s);
    padding-top: 2px;
  }
</style>
