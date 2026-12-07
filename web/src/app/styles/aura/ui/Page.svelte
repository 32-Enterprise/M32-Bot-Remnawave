<script lang="ts">
  // Рамка вложенного экрана вида «Свет»: мягкий свет сверху, в браузере кнопка «Назад» (в Telegram её рисует
  // Telegram), крупный заголовок с подписью, содержимое и по желанию нижняя панель с итогом и кнопкой.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../../lib/context'
  import { useApp } from '../../../context'
  import Icon from './Icon.svelte'
  import Light from './Light.svelte'

  interface Props {
    title: string
    /** Подпись под заголовком. */
    hint?: Snippet
    /** Справа от заголовка: короткое действие. */
    aside?: Snippet
    /** Нижняя панель действия; с ней панели вкладок нет. */
    dock?: Snippet
    children: Snippet
  }
  let { title, hint, aside, dock, children }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
</script>

<main class="page" class:docked={!!dock}>
  <Light />
  {#if !tg}
    <button class="au-icon-btn au-press back" type="button" aria-label={$t('app.back')} onclick={() => router.back()}>
      <Icon name="chev-left" size={22} />
    </button>
  {/if}
  <header class="au-head au-rise">
    <div class="row">
      <h1>{title}</h1>
      {#if aside}{@render aside()}{/if}
    </div>
    {#if hint}<p>{@render hint()}</p>{/if}
  </header>
  {@render children()}
</main>
{#if dock}
  <div class="au-dock">
    <div>{@render dock()}</div>
  </div>
{/if}

<style>
  .page {
    position: relative;
    isolation: isolate;
    max-width: 480px;
    min-height: 100dvh;
    margin: 0 auto;
    padding: var(--au-top) 16px calc(var(--safe-bottom) + 112px);
  }
  .docked {
    padding-bottom: calc(var(--safe-bottom) + 156px);
  }
  .back {
    margin: 4px 0 4px;
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
</style>
