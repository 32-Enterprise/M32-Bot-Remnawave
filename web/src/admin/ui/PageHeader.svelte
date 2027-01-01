<script lang="ts">
  import type { Snippet } from 'svelte'

  // Заголовок страницы: название, под ним строка статуса или пояснение, действия справа. Группу меню над названием
  // не повторяем: её видно в меню слева. На узком экране действия уходят под название.
  let { title, description = '', actions }: { title: string; description?: string; actions?: Snippet } = $props()
</script>

<header class="page-head">
  <div class="ph-t">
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
  h1 {
    margin: 0;
    font-size: 24px;
    font-weight: 600;
    line-height: 1.25;
    letter-spacing: -0.02em;
  }
  .desc {
    max-width: 720px;
    margin: 2px 0 0;
    color: var(--ink-3);
    font-size: 14px;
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
