<script lang="ts">
  // Группа строк LinkRow без карточки: тонкая линия между строками от начала подписи, необязательный заголовок группы.
  import type { Snippet } from 'svelte'

  interface Props {
    title?: string
    children: Snippet
  }
  let { title = '', children }: Props = $props()
</script>

<div class="rows">
  {#if title}<h2>{title}</h2>{/if}
  {@render children()}
</div>

<style>
  .rows {
    display: flex;
    flex-direction: column;
  }
  h2 {
    margin: 0 0 2px;
    color: var(--hint);
    font-size: 14px;
    font-weight: 600;
    letter-spacing: 0;
  }
  .rows > :global(.row + .row)::before {
    content: '';
    position: absolute;
    top: 0;
    left: 50px;
    right: 0;
    height: 1px;
    background: var(--line);
  }
</style>
