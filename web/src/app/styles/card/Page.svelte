<script lang="ts">
  // Страница вида: отступ сверху под кнопками Telegram, снизу над панелью вкладок или над нижней кнопкой потока.
  // Фон ровный: цвет на экране несёт карта бренда. В браузере у вложенного экрана своя кнопка «Назад».
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import Icon from './Icon.svelte'

  interface Props {
    title?: string
    /** Справа от заголовка: цифра или короткое действие. */
    aside?: Snippet
    /** Под заголовком: одна-две строки подсказки. */
    lead?: Snippet
    /** Вложенный экран: в браузере кнопка «Назад». */
    back?: boolean
    /** Внизу кнопка потока, панели вкладок нет. */
    flow?: boolean
    class?: string
    children: Snippet
  }
  let { title = '', aside, lead, back = false, flow = false, class: cls = '', children }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
</script>

<main class="page {cls}" class:flow>
  {#if back && !tg}
    <button class="back" type="button" aria-label={$t('app.back')} onclick={() => router.back()}><Icon name="back" /></button>
  {/if}
  {#if title}
    <header class="head rise">
      <h1>{title}</h1>
      {@render aside?.()}
    </header>
    {#if lead}<p class="lead rise d1">{@render lead()}</p>{/if}
  {/if}
  {@render children()}
</main>

<style>
  .page {
    position: relative;
    isolation: isolate;
    max-width: 480px;
    min-height: 100dvh;
    margin: 0 auto;
    padding: var(--top) max(var(--m), var(--safe-right)) var(--low) max(var(--m), var(--safe-left));
  }
  .flow {
    padding-bottom: calc(var(--safe-bottom) + 150px);
  }
  .back {
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    margin: -6px 0 6px -10px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: transparent;
    color: var(--text);
    cursor: pointer;
  }
  .back:active {
    background: var(--press);
  }
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  h1 {
    min-width: 0;
    font: 650 28px/34px var(--font);
    letter-spacing: -0.022em;
  }
  .lead {
    margin-top: 6px;
    color: var(--hint);
    font: 400 15px/21px var(--font);
    text-wrap: pretty;
  }
  .lead :global(b) {
    color: var(--text);
    font-weight: 500;
  }
</style>
