<script lang="ts">
  import { tick } from 'svelte'
  import type { LogEntry } from './customView'
  import Icon from './ui/Icon.svelte'

  // Журнал моста под телефоном превью: время, метка и текст, новые снизу. Список сам листается к последней записи.
  // «Перезапустить» грузит дизайн заново с чистым журналом.
  let { entries, onrestart }: { entries: LogEntry[]; onrestart: () => void } = $props()

  let list = $state<HTMLOListElement | null>(null)

  $effect(() => {
    void entries.length
    void tick().then(() => list?.scrollTo({ top: list.scrollHeight }))
  })
</script>

<section class="blog" aria-labelledby="blog-h">
  <header>
    <h3 id="blog-h">Журнал моста</h3>
    <button type="button" class="quiet" onclick={onrestart}><Icon name="refresh" size={14} />Перезапустить</button>
  </header>
  {#if entries.length === 0}
    <p class="empty">Здесь появятся hello, ready, запросы дизайна и ошибки</p>
  {:else}
    <ol bind:this={list} aria-live="polite">
      {#each entries as e (e.id)}
        <li class={e.tone}><time>{e.at}</time><span class="tag">{e.tag}</span><span class="tx">{e.text}</span></li>
      {/each}
    </ol>
  {/if}
</section>

<style>
  .blog {
    width: 100%;
    margin-top: 20px;
  }
  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 6px;
  }
  h3 {
    margin: 0;
    font-size: 13px;
    font-weight: 600;
  }
  header button {
    min-height: 28px;
    margin-right: -8px;
    padding: 0 8px;
    font-size: 12px;
  }
  ol,
  .empty {
    margin: 0;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
  }
  ol {
    max-height: 196px;
    overflow-y: auto;
    padding: 4px 0;
    list-style: none;
  }
  li {
    display: grid;
    grid-template-columns: 60px 64px minmax(0, 1fr);
    gap: 8px;
    padding: 4px 12px;
    font-size: 12px;
    line-height: 1.45;
  }
  time,
  .tag {
    font-family: var(--code);
    font-variant-numeric: tabular-nums;
  }
  time {
    color: var(--ink-3);
  }
  .tag {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .ok .tag {
    color: var(--ok-fg);
  }
  .danger .tag {
    color: var(--danger-fg);
  }
  .muted .tag {
    color: var(--ink-3);
  }
  .tx {
    overflow-wrap: anywhere;
  }
  .muted .tx {
    color: var(--ink-2);
  }
  .empty {
    padding: 14px 12px;
    color: var(--ink-3);
    font-size: 12px;
  }
</style>
