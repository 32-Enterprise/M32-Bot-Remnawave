<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'
  import type { IconName } from './icons'

  // Кнопка админки: главная (цвет бренда, одна на экран), обычная, тихая и опасная; высота 32 или 36.
  // С href это ссылка того же вида. Значок слева, подпись детьми.
  let {
    variant = 'secondary',
    size = 32,
    href,
    type = 'button',
    disabled = false,
    icon,
    label,
    title,
    expanded,
    onclick,
    children,
  }: {
    variant?: 'primary' | 'secondary' | 'quiet' | 'danger'
    size?: 32 | 36
    href?: string
    type?: 'button' | 'submit'
    disabled?: boolean
    icon?: IconName
    label?: string
    title?: string
    expanded?: boolean
    onclick?: (e: MouseEvent) => void
    children?: Snippet
  } = $props()

  const cls = $derived(['btn', variant === 'secondary' ? '' : variant, size === 36 ? 'lg' : '', children ? '' : 'icon'].filter(Boolean).join(' '))
</script>

{#if href}
  <a class={cls} {href} {title} aria-label={label} {onclick}>{#if icon}<Icon name={icon} />{/if}{@render children?.()}</a>
{:else}
  <button class={cls} {type} {disabled} {title} aria-label={label} aria-expanded={expanded} {onclick}
    >{#if icon}<Icon name={icon} />{/if}{@render children?.()}</button
  >
{/if}
