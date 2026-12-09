<script lang="ts">
  // Строка списка: подпись и подсказка, справа значение, отметка выбора или своё. Значок без подложки и только
  // там, где он различает строки (способ оплаты). С onclick строка кнопка целиком, без стрелки.
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import type { CardIcon } from './icons'

  interface Props {
    title: string
    sub?: string
    /** Хвост подсказки цветом внимания: «не хватает 390 ₽». */
    subWarn?: string
    icon?: CardIcon
    /** Цвет подписи: accent для строки-действия, danger для опасной. */
    tone?: '' | 'accent' | 'danger'
    /** Подпись тише значения: строка реквизитов «Трафик … без лимита». */
    muted?: boolean
    /** Значение справа; plus красит его в цвет прихода, quiet делает подсказкой («сегодня»). */
    value?: string
    plus?: boolean
    quiet?: boolean
    /** Строка выбора в radiogroup. */
    radio?: boolean
    checked?: boolean
    disabled?: boolean
    label?: string
    onclick?: () => void
    right?: Snippet
  }
  let { title, sub = '', subWarn = '', icon, tone = '', muted = false, value = '', plus = false, quiet = false, radio = false, checked = false, disabled = false, label, onclick, right }: Props = $props()
</script>

{#snippet inner()}
  {#if icon}<span class="ico"><Icon name={icon} size={22} /></span>{/if}
  <span class="txt">
    <span class="t {tone}" class:muted>{title}</span>
    {#if sub || subWarn}<span class="s">{sub}{#if subWarn}<span class="warn">{subWarn}</span>{/if}</span>{/if}
  </span>
  {#if right}
    {@render right()}
  {:else if radio}
    <span class="radio" aria-hidden="true"></span>
  {:else if value}
    <span class="v num" class:plus class:quiet>{value}</span>
  {/if}
{/snippet}

{#if onclick}
  <button class="c-row" class:with={icon} class:on={checked} type="button" role={radio ? 'radio' : undefined} aria-checked={radio ? checked : undefined} aria-label={label} {disabled} {onclick}>
    {@render inner()}
  </button>
{:else}
  <div class="c-row" class:with={icon} class:off={disabled}>{@render inner()}</div>
{/if}

<style>
  .c-row {
    position: relative;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    column-gap: 16px;
    width: 100%;
    min-height: 56px;
    padding: 12px 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    transition: opacity 0.15s;
  }
  .c-row.with {
    grid-template-columns: 24px minmax(0, 1fr) auto;
    column-gap: 14px;
  }
  button.c-row {
    cursor: pointer;
    touch-action: manipulation;
  }
  button.c-row:active:not(:disabled) {
    opacity: 0.55;
  }
  button.c-row:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
    border-radius: 4px;
  }
  .c-row:disabled,
  .off {
    opacity: 0.45;
  }
  .ico {
    display: grid;
    place-items: center;
    color: var(--hint);
  }
  .txt {
    min-width: 0;
  }
  .t {
    display: block;
    overflow: hidden;
    font: 500 16px/21px var(--font);
    letter-spacing: -0.01em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .t.accent {
    color: var(--link);
  }
  .t.danger {
    color: var(--danger);
  }
  .t.muted {
    color: var(--hint);
    font-weight: 400;
  }
  .s {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 14px/19px var(--font);
    text-wrap: pretty;
  }
  .warn {
    color: var(--warn);
  }
  .v {
    font: 500 16px/21px var(--font);
    letter-spacing: -0.01em;
    text-align: right;
    white-space: nowrap;
  }
  .plus {
    color: var(--ok);
  }
  .quiet {
    color: var(--hint);
    font: 400 14px/19px var(--font);
    letter-spacing: 0;
  }
  .radio {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--hint) 60%, transparent);
    transition: box-shadow 0.18s var(--ease);
  }
  .on .radio {
    box-shadow: inset 0 0 0 7px var(--accent);
  }
</style>
