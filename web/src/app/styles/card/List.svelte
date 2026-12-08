<script lang="ts">
  // Группа строк Row без коробки: строки разделены волосяной линией, группа держится на пробеле вокруг.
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
  .list > :global(.c-row + .c-row) {
    box-shadow: inset 0 1px 0 var(--hair);
  }
</style>
