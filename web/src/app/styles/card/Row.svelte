<script lang="ts">
  // Строка списка: значок или номер шага, подпись и подсказка, справа значение, отметка выбора, стрелка или своё.
  // С onclick строка кнопка, иначе просто строка.
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import type { CardIcon } from './icons'

  interface Props {
    title: string
    sub?: string
    /** Хвост подсказки цветом внимания: «не хватает 390 ₽». */
    subWarn?: string
    icon?: CardIcon
    /** Значок в круге, а не в скруглённом квадрате. */
    round?: boolean
    tone?: '' | 'accent' | 'ok' | 'warn' | 'danger'
    /** Номер шага вместо значка. */
    step?: number
    /** Значение справа; plus красит его в цвет прихода. */
    value?: string
    plus?: boolean
    chev?: boolean
    /** Строка выбора в radiogroup. */
    radio?: boolean
    checked?: boolean
    disabled?: boolean
    /** Подпись цветом ссылки: строка-действие. */
    link?: boolean
    label?: string
    onclick?: () => void
    right?: Snippet
  }
  let { title, sub = '', subWarn = '', icon, round = false, tone = '', step, value = '', plus = false, chev = false, radio = false, checked = false, disabled = false, link = false, label, onclick, right }: Props = $props()
</script>

{#snippet inner()}
  {#if step !== undefined}
    <span class="step num">{step}</span>
  {:else if icon}
    <span class="ico {tone}" class:round><Icon name={icon} size={22} /></span>
  {:else}
    <span></span>
  {/if}
  <span class="txt">
    <span class="t" class:link>{title}</span>
    {#if sub || subWarn}<span class="s">{sub}{#if subWarn}<span class="warn">{subWarn}</span>{/if}</span>{/if}
  </span>
  {#if right}
    {@render right()}
  {:else if radio}
    <span class="radio"><Icon name="check" size={16} /></span>
  {:else if value}
    <span class="v num" class:plus>{value}</span>
  {:else if chev}
    <span class="chev"><Icon name="chev" size={20} /></span>
  {:else}
    <span></span>
  {/if}
{/snippet}

{#if onclick}
  <button class="c-row" class:on={checked} type="button" role={radio ? 'radio' : undefined} aria-checked={radio ? checked : undefined} aria-label={label} {disabled} {onclick}>
    {@render inner()}
  </button>
{:else}
  <div class="c-row" class:off={disabled}>{@render inner()}</div>
{/if}

<style>
  .c-row {
    position: relative;
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr) auto;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 64px;
    padding: 12px 16px;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    transition: background-color 0.15s;
  }
  button.c-row {
    cursor: pointer;
    touch-action: manipulation;
  }
  button.c-row:active:not(:disabled) {
    background: var(--press);
  }
  button.c-row:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
  .c-row:disabled,
  .off {
    opacity: 0.55;
  }
  .ico {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border-radius: 12px;
    background: var(--surface-2);
    color: var(--text);
  }
  .ico.round {
    border-radius: 50%;
  }
  .ico.accent {
    background: color-mix(in srgb, var(--accent) 16%, transparent);
    color: var(--link);
  }
  .ico.ok {
    background: color-mix(in srgb, var(--ok) 16%, transparent);
    color: var(--ok);
  }
  .ico.warn {
    background: color-mix(in srgb, var(--warn) 16%, transparent);
    color: var(--warn);
  }
  .ico.danger {
    background: color-mix(in srgb, var(--danger) 14%, transparent);
    color: var(--danger);
  }
  .step {
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--line);
    font: 600 16px/1 var(--font);
  }
  .txt {
    min-width: 0;
  }
  .t {
    display: block;
    overflow: hidden;
    font: 500 16px/20px var(--font);
    letter-spacing: -0.01em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .t.link {
    color: var(--link);
  }
  .s {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
    text-wrap: pretty;
  }
  .warn {
    color: var(--warn);
  }
  .v {
    font: 500 16px/20px var(--font);
    letter-spacing: -0.01em;
    text-align: right;
    white-space: nowrap;
  }
  .plus {
    color: var(--ok);
  }
  .chev {
    color: var(--hint);
    opacity: 0.6;
  }
  .radio {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--line);
    color: transparent;
    --i-w: 2.6;
  }
  .on .radio {
    background: var(--accent);
    box-shadow: none;
    color: var(--accent-text);
  }
</style>
