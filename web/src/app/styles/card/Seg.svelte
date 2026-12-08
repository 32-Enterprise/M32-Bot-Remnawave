<script lang="ts">
  // Переключатель из двух-трёх вариантов на всю ширину: выбранный приподнят светлой плашкой.
  interface Item {
    key: string
    text: string
  }
  interface Props {
    items: Item[]
    value: string
    label: string
    onpick: (key: string) => void
  }
  let { items, value, label, onpick }: Props = $props()
</script>

<div class="seg rise d1" role="tablist" aria-label={label}>
  {#each items as it (it.key)}
    <button type="button" role="tab" aria-selected={it.key === value} class:on={it.key === value} onclick={() => it.key !== value && onpick(it.key)}>{it.text}</button>
  {/each}
</div>

<style>
  .seg {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    margin-top: 16px;
    padding: 3px;
    border-radius: 12px;
    background: var(--surface-2);
  }
  button {
    position: relative;
    height: 38px;
    padding: 0 14px;
    border: 0;
    border-radius: 9px;
    background: transparent;
    color: var(--hint-on-tone);
    font: 500 15px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
    transition:
      background-color 0.2s,
      color 0.2s;
  }
  /* Высота касания 44: плашка 38 и поля серого фона. */
  button::after {
    content: '';
    position: absolute;
    inset: -3px 0;
  }
  .on {
    background: var(--seg-on);
    color: var(--text);
    box-shadow:
      0 1px 2px rgb(0 0 0 / 0.12),
      0 0 0 0.5px var(--hair);
  }
  button:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
</style>
