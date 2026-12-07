<script lang="ts">
  // Шапка экрана: крупный заголовок, в браузере кнопка «Назад» (в Telegram её рисует сам Telegram), справа место
  // для короткого действия или цифры.
  import type { Snippet } from 'svelte'
  import { useT } from '../../lib/context'
  import { useApp } from '../context'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    /** Подпись под заголовком: одна короткая строка. */
    hint?: string
    aside?: Snippet
  }
  let { title, hint = '', aside }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
</script>

<header class="head">
  {#if !tg}
    <button class="back" type="button" aria-label={$t('app.back')} onclick={() => router.back()}>
      <Icon name="back" size={22} stroke={2.2} />
    </button>
  {/if}
  <div class="row">
    <div class="titles">
      <h1>{title}</h1>
      {#if hint}<p class="hint">{hint}</p>{/if}
    </div>
    {#if aside}<div class="aside">{@render aside()}</div>{/if}
  </div>
</header>

<style>
  .head {
    padding: 6px 0 18px;
  }
  .row {
    display: flex;
    align-items: flex-end;
    gap: 10px;
  }
  .titles {
    flex: 1;
    min-width: 0;
  }
  h1 {
    font-size: 32px;
    line-height: 1.08;
    font-weight: 750;
    letter-spacing: -0.03em;
  }
  .hint {
    margin-top: 6px;
    font-size: 15px;
  }
  .back {
    appearance: none;
    display: grid;
    place-items: center;
    width: 40px;
    height: 40px;
    margin: 0 0 6px -10px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: transparent;
    color: var(--text);
    cursor: pointer;
  }
  .back:active {
    background: var(--surface-2);
  }
  .aside {
    flex: none;
  }
</style>
