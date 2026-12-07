<script lang="ts">
  // Строка-ссылка: значок, подпись, значение справа и стрелка. Ряд таких строк кладут в Rows: между ними тонкая линия.
  import Icon from './Icon.svelte'
  import type { IconName } from './icons'

  interface Props {
    icon: IconName
    label: string
    value?: string
    onclick: () => void
  }
  let { icon, label, value = '', onclick }: Props = $props()
</script>

<button class="row" type="button" {onclick}>
  <span class="ico"><Icon name={icon} size={20} /></span>
  <span class="label">{label}</span>
  {#if value}<span class="value num">{value}</span>{/if}
  <span class="go"><Icon name="chevron" size={16} stroke={2} /></span>
</button>

<style>
  .row {
    appearance: none;
    position: relative;
    display: flex;
    align-items: center;
    gap: 14px;
    width: 100%;
    min-height: 54px;
    padding: 8px 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font: 500 16px/1.25 var(--font);
    text-align: left;
    cursor: pointer;
    touch-action: manipulation;
  }
  .ico {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 11px;
    box-shadow: inset 0 0 0 1px var(--line);
    color: var(--link);
  }
  .label {
    flex: 1;
    min-width: 0;
  }
  .value {
    color: var(--hint);
    font-size: 15px;
  }
  .go {
    color: var(--hint);
  }
  .row:active .label {
    color: var(--hint);
  }
  .row:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
    border-radius: 8px;
  }
</style>
