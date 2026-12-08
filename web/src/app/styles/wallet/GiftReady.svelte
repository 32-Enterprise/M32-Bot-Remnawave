<script lang="ts">
  // Готовый подарок: знак подарка, до какого дня ссылка ждёт друга, QR-код и ссылка с копированием, внизу
  // «Поделиться» (через Telegram). Повтор того же подарка: ссылку второй раз не показываем.
  import { useT } from '../../../lib/context'
  import Qr from '../../../lib/Qr.svelte'
  import { haptic, openChat } from '../../../lib/telegram'
  import { date } from '../../../lib/texts'
  import type { GiftBuyResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { Copier, shortUrl } from '../../model/copy.svelte'
  import { langOf } from '../../model/fail'
  import { shareLink } from '../../model/gift.svelte'
  import Empty from './Empty.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'

  interface Props {
    bought: GiftBuyResponse
  }
  let { bought }: Props = $props()
  const t = useT()
  const { tg, win, me } = useApp()
  const clip = new Copier(win, tg)
  const shown = $derived(bought.link || bought.code)

  function share() {
    haptic(tg, 'light')
    openChat(tg, win, shareLink(bought.link))
  }
</script>

{#if bought.replayed}
  <Head title={$t('app.gift_title')} />
  <Empty icon="gift" color="var(--w-sq-pink)" title={$t('app.gift_ready')} text={$t('app.gift_replayed')} />
{:else}
  <Head title={$t('app.gift_ready')} hint={$t('app.gift_ready_hint', { date: date(bought.expires_at, langOf($me)) })} />
  <section class="w-group card w-rise d1">
    {#if bought.link}
      <span class="qr"><Qr value={bought.link} label={$t('app.gift_qr')} /></span>
    {:else}
      <span class="w-sq xl" style:--c="var(--w-sq-pink)"><I name="gift" /></span>
    {/if}
    <b class="w-url code">{bought.link ? shortUrl(bought.link) : bought.code}</b>
    <button class="w-btn small soft w-tap" type="button" onclick={() => clip.copy(shown)}>
      <I name={clip.copied ? 'check' : 'copy'} size="s18" />{clip.copied ? $t('app.connect_copied') : $t('app.home_copy')}
    </button>
  </section>
  {#if bought.link}
    <div class="w-mainbar">
      <button class="w-btn w-tap" type="button" onclick={share}><I name="share" />{$t('app.ref_share')}</button>
    </div>
  {/if}
{/if}

<style>
  .card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    padding: 20px 16px;
  }
  .qr {
    width: 196px;
    padding: 8px;
    border-radius: 16px;
    background: var(--qr-paper);
    box-shadow: inset 0 0 0 1px var(--line);
  }
  .code {
    max-width: 100%;
    font-size: 15px;
  }
</style>
