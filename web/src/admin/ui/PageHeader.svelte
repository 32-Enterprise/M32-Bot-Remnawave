<script lang="ts">
  import type { Snippet } from 'svelte'

  // Заголовок страницы: группа меню мелкой подписью над названием (разделитель только между частями пути, не
  // после последней), крупное название, под ним строка статуса или пояснение, действия справа.
  // На узком экране действия уходят под название.
  let {
    title,
    crumbs = [],
    description = '',
    actions,
  }: { title: string; crumbs?: { title: string; href?: string }[]; description?: string; actions?: Snippet } = $props()
</script>

<header class="page-head">
  <div class="ph-t">
    {#if crumbs.length}
      <nav class="crumbs" aria-label="Путь">
        {#each crumbs as c, i (c.title)}{#if i}<span class="sep" aria-hidden="true">/</span>{/if}{#if c.href}<a href={c.href}>{c.title}</a
            >{:else}<span>{c.title}</span>{/if}{/each}
      </nav>
    {/if}
    <h1>{title}</h1>
    {#if description}<p class="desc">{description}</p>{/if}
  </div>
  {#if actions}<div class="ph-a">{@render actions()}</div>{/if}
</header>

<style>
  .page-head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: 12px 24px;
    margin-bottom: 28px;
  }
  .ph-t {
    min-width: 0;
  }
  .crumbs {
    display: flex;
    gap: 6px;
    margin-bottom: 4px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .crumbs a {
    color: var(--ink-3);
  }
  .crumbs a:hover {
    color: var(--ink);
    text-decoration: none;
  }
  .sep {
    color: var(--n7);
  }
  h1 {
    margin: 0;
    font-size: 32px;
    font-weight: 600;
    line-height: 1.2;
    letter-spacing: -0.02em;
  }
  .desc {
    max-width: 720px;
    margin: 6px 0 0;
    color: var(--ink-2);
    font-size: 15px;
    line-height: 1.45;
  }
  .ph-a {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  /* Телефон: действия занимают свою строку целиком, экран может растянуть их по ширине. */
  @media (max-width: 640px) {
    .ph-a {
      flex: 1 1 auto;
      justify-content: flex-end;
    }
  }
</style>
