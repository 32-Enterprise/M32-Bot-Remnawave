<script lang="ts">
  // Группа строк Row на поверхности со скруглением; между строками волосяная линия от начала подписи.
  import type { Snippet } from 'svelte'

  interface Props {
    /** Группа выбора: radiogroup с подписью. */
    role?: 'radiogroup' | 'list'
    label?: string
    class?: string
    children: Snippet
  }
  let { role, label, class: cls = '', children }: Props = $props()
</script>

<div class="list {cls}" {role} aria-label={label}>
  {@render children()}
</div>

<style>
  .list {
    overflow: hidden;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
  }
  .list > :global(.c-row + .c-row)::before {
    content: '';
    position: absolute;
    top: 0;
    left: 68px;
    right: 0;
    height: 1px;
    background: var(--hair);
  }
</style>
