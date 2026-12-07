<script lang="ts">
  // Свои подарки: тариф и срок, цена, что с подарком. Незабранный открывает шторку: показать ссылку заново
  // или вернуть деньги. Подарков нет: блока нет.
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { GiftsResponse, GiftView } from '../../../lib/types.gen'
  import type { Loader } from '../../../lib/view'
  import type { GiftFlow } from '../../model/gift.svelte'
  import Block from './Block.svelte'
  import List from './List.svelte'
  import Row from './Row.svelte'
  import Sheet from './Sheet.svelte'

  interface Props {
    gifts: Loader<GiftsResponse>
    flow: GiftFlow
    lang: string
  }
  let { gifts, flow, lang }: Props = $props()
  const t = useT()
  let open = $state<GiftView | null>(null)
  const list = $derived($gifts.status === 'ready' ? $gifts.data.gifts : [])

  function status(g: GiftView): string {
    const s = $t('app.gift_status_' + g.status)
    return g.status === 'open' ? `${s}, ${$t('app.gift_until', { date: date(g.expires_at, lang) })}` : s
  }

  async function back(g: GiftView) {
    open = null
    await flow.giveBack(g.id)
  }
</script>

{#if list.length > 0}
  <Block title={$t('app.gift_mine')} class="d5">
    <List>
      {#each list as g (g.id)}
        <Row icon="gift" title={$t('app.gift_line', { tariff: g.tariff, days: g.days })} sub={status(g)} value={money($t, g.price, lang)} onclick={g.status === 'open' ? () => (open = g) : undefined} />
      {/each}
    </List>
    {#if flow.returned}<p class="ok" role="status">{$t('app.gift_returned', { amount: flow.returned })}</p>{/if}
  </Block>
{/if}

{#if open}
  {@const g = open}
  <Sheet label={$t('app.gift_line', { tariff: g.tariff, days: g.days })} onclose={() => (open = null)}>
    <h2 class="h">{$t('app.gift_line', { tariff: g.tariff, days: g.days })}</h2>
    <p class="p">{status(g)}</p>
    <div class="btns">
      <button class="btn wide" type="button" onclick={() => ((open = null), flow.again(g.id))}>{$t('app.gift_show')}</button>
      <button class="btn danger wide" type="button" onclick={() => back(g)}>{$t('app.gift_return')}</button>
    </div>
  </Sheet>
{/if}

<style>
  .ok {
    margin: 12px 4px 0;
    color: var(--ok);
    font: 500 14px/19px var(--font);
  }
  .h {
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .p {
    margin-top: 6px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
  .btns {
    display: grid;
    gap: 8px;
    margin-top: 24px;
  }
</style>
