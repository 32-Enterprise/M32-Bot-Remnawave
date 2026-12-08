<script lang="ts">
  // Переключатель словами: варианты в строку над волосяной линией, выбранный подчёркнут цветом бренда. Вкладки
  // (tab) или выбор (radio). Не влез по ширине: строка прокручивается, выбранный всегда виден.
  import type { Snippet } from 'svelte'

  interface Item {
    key: string
    text: string
  }
  interface Props {
    items: Item[]
    value: string
    label: string
    kind?: 'tab' | 'radio'
    class?: string
    onpick: (key: string) => void
    /** Своё содержимое варианта перед текстом. */
    lead?: Snippet<[string]>
  }
  let { items, value, label, kind = 'tab', class: cls = '', onpick, lead }: Props = $props()

  function seen(row: HTMLElement) {
    $effect(() => {
      void value
      const on = row.querySelector<HTMLElement>('.on')
      if (!on) return
      const right = on.offsetLeft + on.offsetWidth - row.clientWidth
      row.scrollLeft = Math.min(Math.max(row.scrollLeft, right), on.offsetLeft)
    })
  }
</script>

<div class="seg {cls}" role={kind === 'tab' ? 'tablist' : 'radiogroup'} aria-label={label} {@attach seen}>
  {#each items as it (it.key)}
    {@const on = it.key === value}
    <button type="button" role={kind} aria-selected={kind === 'tab' ? on : undefined} aria-checked={kind === 'radio' ? on : undefined} class:on onclick={() => !on && onpick(it.key)}>
      {@render lead?.(it.key)}{it.text}
    </button>
  {/each}
</div>

<style>
  .seg {
    display: flex;
    gap: 24px;
    margin-top: 16px;
    overflow-x: auto;
    scrollbar-width: none;
    box-shadow: inset 0 -1px 0 var(--hair);
  }
  .seg::-webkit-scrollbar {
    display: none;
  }
  button {
    position: relative;
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 44px;
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--hint-on-tone);
    font: 500 16px/1 var(--font);
    letter-spacing: -0.01em;
    cursor: pointer;
    touch-action: manipulation;
    transition: color 0.2s;
  }
  button::after {
    content: '';
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    height: 2px;
    border-radius: 1px;
    background: var(--accent);
    transform: scaleX(0);
    transition: transform 0.22s var(--ease);
  }
  .on {
    color: var(--text);
  }
  .on::after {
    transform: none;
  }
  button:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
</style>
