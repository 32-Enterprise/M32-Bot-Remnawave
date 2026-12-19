<script lang="ts">
  import type { Snippet } from 'svelte'

  // Карточка: нейтральная поверхность с тонкой рамкой. Сверху заголовок, пояснение и действия справа, ниже тело.
  // flush: тело без отступов (таблица во всю ширину карточки).
  let {
    title = '',
    description = '',
    id,
    flush = false,
    actions,
    children,
  }: { title?: string; description?: string; id?: string; flush?: boolean; actions?: Snippet; children: Snippet } = $props()
</script>

<section class="card" aria-labelledby={title && id ? id : undefined}>
  {#if title || actions}
    <header class="card-h">
      <div class="card-t">
        {#if title}<h2 {id}>{title}</h2>{/if}
        {#if description}<p>{description}</p>{/if}
      </div>
      {#if actions}<div class="card-a">{@render actions()}</div>{/if}
    </header>
  {/if}
  <div class="card-b" class:flush>{@render children()}</div>
</section>

<style>
  .card {
    min-width: 0;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
    box-shadow: var(--card-shadow);
  }
  .card-h {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    padding: 18px 20px 0;
  }
  .card-t {
    min-width: 0;
  }
  h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
    line-height: 1.4;
  }
  p {
    margin: 2px 0 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  .card-a {
    display: flex;
    flex: none;
    align-items: center;
    gap: 8px;
  }
  .card-b {
    padding: 16px 20px 20px;
  }
  .card-b.flush {
    padding: 12px 0 0;
  }
  .card-b:only-child {
    padding-top: 20px;
  }
  .card-b.flush:only-child {
    padding-top: 0;
  }
</style>
