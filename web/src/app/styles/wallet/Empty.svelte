<script lang="ts">
  // Пустое место экрана «Кошелька» группой: значок в квадрате, что случилось и что сделать, ниже кнопка экрана.
  import type { Snippet } from 'svelte'
  import type { WIcon } from './icons'
  import I from './I.svelte'

  interface Props {
    icon: WIcon
    /** Цвет квадрата: токен вида, например var(--w-sq-gray). */
    color?: string
    title: string
    text?: string
    children?: Snippet
  }
  let { icon, color = 'var(--w-sq-gray)', title, text = '', children }: Props = $props()
</script>

<section class="w-group w-empty w-rise d1">
  <span class="w-sq xl" style:--c={color}><I name={icon} /></span>
  <b>{title}</b>
  {#if text}<p>{text}</p>{/if}
  {#if children}<div class="act">{@render children()}</div>{/if}
</section>
