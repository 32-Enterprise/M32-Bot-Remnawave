<script lang="ts">
  // Экран из одного сообщения: блокировка, техработы, сбой запуска. Сверху иконка сервиса.
  import type { Snippet } from 'svelte'
  import Logo from './ui/Logo.svelte'

  interface Props {
    title: string
    hint?: string
    children?: Snippet
  }
  let { title, hint = '', children }: Props = $props()
</script>

<main class="notice" role="alert">
  <Logo size={64} />
  <h1>{title}</h1>
  {#if hint}<p class="hint">{hint}</p>{/if}
  {@render children?.()}
</main>

<style>
  .notice {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    max-width: 380px;
    min-height: 100dvh;
    margin: 0 auto;
    padding: max(24px, var(--safe-top)) 24px max(40px, var(--safe-bottom));
    justify-content: center;
    text-align: center;
  }
  h1 {
    font-size: 22px;
    line-height: 1.25;
    font-weight: 700;
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
</style>
