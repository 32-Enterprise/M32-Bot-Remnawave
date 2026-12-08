<script lang="ts">
  // Подарок готов: карта подарка, одноразовая ссылка или код, QR и снизу «Скопировать» и «Поделиться».
  // Показ повторный (ссылка уже была): только объяснение.
  import { useT } from '../../../lib/context'
  import Qr from '../../../lib/Qr.svelte'
  import { openChat } from '../../../lib/telegram'
  import { date } from '../../../lib/texts'
  import type { GiftBuyResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { Copier } from '../../model/copy.svelte'
  import { shareLink } from '../../model/gift.svelte'
  import Bar from './Bar.svelte'
  import Card from './Card.svelte'
  import { monogram } from './format'
  import Icon from './Icon.svelte'
  import Page from './Page.svelte'

  interface Props {
    bought: GiftBuyResponse
    lang: string
    brand: string
  }
  let { bought, lang, brand }: Props = $props()
  const t = useT()
  const { tg, win } = useApp()
  const clip = new Copier(win, tg)
  const shown = $derived(bought.link || bought.code)
</script>

<Page title={$t('app.gift_ready')} back flow scene="brand">
  <div class="solo">
    <Card material="black" seed={9} class="deal d1" shine>
      <span class="top"><span class="mark">{monogram(brand)}</span><span class="brand">{brand}</span><span class="tier">{$t('app.card_gift_card')}</span></span>
      <span></span>
      <span class="foot"><span class="gift"><Icon name="gift" size={34} /></span></span>
    </Card>
  </div>
  {#if bought.replayed}
    <p class="note rise d2">{$t('app.gift_replayed')}</p>
  {:else}
    <p class="note rise d2">{$t('app.gift_ready_hint', { date: date(bought.expires_at, lang) })}</p>
    <p class="code rise d2">{shown}</p>
    {#if bought.link}<div class="qr rise d3"><Qr value={bought.link} label={$t('app.gift_qr')} /></div>{/if}
  {/if}
</Page>

{#if !bought.replayed}
  <Bar>
    <div class="two">
      <button class="btn grow" type="button" onclick={() => clip.copy(shown)}><Icon name={clip.copied ? 'check' : 'copy'} size={20} />{clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')}</button>
      {#if bought.link}<button class="btn soft grow" type="button" onclick={() => openChat(tg, win, shareLink(bought.link))}><Icon name="share" size={20} />{$t('app.ref_share')}</button>{/if}
    </div>
  </Bar>
{/if}

<style>
  .solo {
    margin-top: 24px;
    padding: 0 6px;
  }
  .gift {
    --i-w: 1.5;
    opacity: 0.9;
  }
  .note {
    margin-top: 28px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-wrap: pretty;
  }
  .code {
    margin-top: 12px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
    font: 500 15px/20px var(--font);
    overflow-wrap: anywhere;
    user-select: all;
  }
  .qr {
    width: min(220px, 60vw);
    margin: 20px auto 0;
    padding: 12px;
    border-radius: 20px;
    background: #fff;
  }
  .two {
    display: flex;
    gap: 8px;
  }
  .grow {
    flex: 1;
    gap: 8px;
  }
</style>
