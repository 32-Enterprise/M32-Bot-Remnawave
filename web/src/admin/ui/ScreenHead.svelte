<script lang="ts">
  import type { Snippet } from 'svelte'
  import BarActions from './BarActions.svelte'

  // Шапка экрана в виде «Пульт»: название уже стоит путём в шапке листа, поэтому на листе только строка пояснения,
  // главное действие уходит в шапку листа справа. На телефоне шапки листа нет: там название и действие на листе.
  let { title, note = '', action }: { title: string; note?: string; action?: Snippet } = $props()
</script>

{#if action}<BarActions>{@render action()}</BarActions>{/if}

<header class="screen-head">
  <h1 class="phone">{title}</h1>
  {#if note}<p class="screen-note">{note}</p>{/if}
  {#if action}<div class="screen-action phone">{@render action()}</div>{/if}
</header>

<style>
  .screen-head {
    display: block;
    margin-bottom: 20px;
  }
  .screen-note {
    max-width: 680px;
    margin: 0;
    font-size: 13px;
  }
  .phone {
    display: none;
  }
  @media (max-width: 760px) {
    .screen-head {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px 12px;
      margin-bottom: 16px;
    }
    .phone {
      display: flex;
    }
    h1 {
      flex: 1 1 auto;
      margin: 0;
      font-size: 24px;
    }
    .screen-note {
      order: 3;
      width: 100%;
    }
  }
</style>
