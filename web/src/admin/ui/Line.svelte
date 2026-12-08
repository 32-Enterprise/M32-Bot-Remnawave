<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  // Строка настройки на листе: слева название и пояснение, справа поле, значение или кнопки. С href строка
  // целиком ссылка со стрелкой (настройка живёт на другом экране), с id название подписывает поле справа.
  let { label, hint = '', id = '', href = '', children }: { label: string; hint?: string; id?: string; href?: string; children?: Snippet } =
    $props()
</script>

{#snippet text()}
  {#if id}<label class="l" for={id}><b>{label}</b>{#if hint}<small>{hint}</small>{/if}</label>
  {:else}<span class="l"><b>{label}</b>{#if hint}<small>{hint}</small>{/if}</span>{/if}
{/snippet}

{#if href}
  <a class="line" {href}>{@render text()}<span class="c">{@render children?.()}<Icon name="chev" size={14} /></span></a>
{:else}
  <div class="line">{@render text()}<div class="c">{@render children?.()}</div></div>
{/if}

<style>
  .line {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    gap: 24px;
    align-items: center;
    padding: 14px 0;
    border-bottom: 1px solid var(--rule-2);
    color: inherit;
    text-decoration: none;
  }
  a.line:hover b {
    text-decoration: underline;
    text-decoration-color: var(--ink-3);
  }
  .l b {
    display: block;
    font-size: 14px;
    font-weight: 500;
  }
  .l small {
    display: block;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
    line-height: 1.4;
  }
  .c {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 10px;
    min-width: 0;
    color: var(--ink-2);
    font-size: 13px;
  }
  a .c :global(svg) {
    flex: none;
    color: var(--ink-3);
  }
  @media (max-width: 760px) {
    .line {
      grid-template-columns: minmax(0, 1fr);
      gap: 10px;
    }
    .c {
      flex-wrap: wrap;
      justify-content: flex-start;
    }
  }
</style>
