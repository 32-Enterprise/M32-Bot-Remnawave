<script lang="ts">
  // Раздел экрана: заголовок, справа подсказка или ссылка со стрелкой, под ним содержимое.
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  interface Props {
    title?: string
    /** Подсказка справа от заголовка. */
    note?: string
    /** Ссылка справа от заголовка. */
    link?: { text: string; go: () => void }
    class?: string
    children: Snippet
  }
  let { title = '', note = '', link, class: cls = '', children }: Props = $props()
</script>

<section class="block rise {cls}">
  {#if title}
    <header class="bh">
      <h2>{title}</h2>
      {#if link}
        <button class="aside go num" type="button" onclick={link.go}>{link.text}<Icon name="chev" size={16} /></button>
      {:else if note}
        <span class="aside num">{note}</span>
      {/if}
    </header>
  {/if}
  {@render children()}
</section>

<style>
  .block {
    margin-top: 32px;
  }
  .bh {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    padding: 0 4px 12px;
  }
  h2 {
    font: 600 20px/24px var(--font);
    letter-spacing: -0.015em;
  }
  .aside {
    flex: none;
    color: var(--hint);
    font: 500 15px/20px var(--font);
  }
  .go {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    min-height: 44px;
    margin: -12px -8px -12px 0;
    padding: 0 8px;
    border: 0;
    background: none;
    color: var(--link);
    cursor: pointer;
    --i-w: 2;
  }
</style>
