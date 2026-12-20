<script lang="ts">
  // Свои подарки группой строк: тариф и срок, состояние, цена. Незабранный открывает шторку: показать ссылку
  // заново или вернуть деньги. Пока подарков нет, блока нет.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { GiftsResponse, GiftView } from '../../../lib/types.gen'
  import type { Loader } from '../../../lib/view'
  import type { GiftFlow } from '../../model/gift.svelte'
  import Drawer from './Drawer.svelte'
  import { dayMonth } from './format'
  import I from './I.svelte'

  interface Props {
    flow: GiftFlow
    gifts: Loader<GiftsResponse>
    lang: string
  }
  let { flow, gifts, lang }: Props = $props()
  const t = useT()
  let open = $state<GiftView | null>(null)

  async function act(fn: () => Promise<void>) {
    await fn()
    if (!flow.failure) open = null
  }
  const statusOf = (g: GiftView) => $t('app.gift_status_' + g.status) + (g.status === 'open' ? ', ' + $t('app.gift_until', { date: dayMonth(g.expires_at, lang) }) : '')
</script>

{#if $gifts.status === 'ready' && $gifts.data.gifts.length > 0}
  <h2 class="w-q">{$t('app.gift_mine')}</h2>
  <section class="w-group">
    {#each $gifts.data.gifts as g (g.id)}
      <button class="w-row big w-tap" type="button" disabled={g.status !== 'open'} onclick={() => (open = g)}>
        <span class="w-sq lg" style:--c={g.status === 'open' ? 'var(--w-sq-pink)' : 'var(--w-sq-gray)'}><I name="gift" /></span>
        <span class="w-t"><b>{$t('app.gift_line', { tariff: g.tariff, days: g.days })}</b><small>{statusOf(g)}</small></span>
        <span class="w-v"><b class="w-num">{money($t, g.price, lang)}</b></span>
        {#if g.status === 'open'}<I name="chev" chev />{/if}
      </button>
    {/each}
  </section>
  {#if flow.returned}<p class="w-foot ok" role="status">{$t('app.gift_returned', { amount: flow.returned })}</p>{/if}
{/if}

{#if open}
  {@const g = open}
  <Drawer labelledby="gift-open" onclose={() => (open = null)}>
    <span class="w-sq xl mark" style:--c="var(--w-sq-pink)"><I name="gift" /></span>
    <h2 class="w-title" id="gift-open">{$t('app.gift_line', { tariff: g.tariff, days: g.days })}</h2>
    <p class="w-say">{statusOf(g)}</p>
    {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
    <div class="two">
      <button class="w-btn w-tap" type="button" onclick={() => act(() => flow.again(g.id))}><I name="link" />{$t('app.gift_show')}</button>
      <button class="w-btn danger tint w-tap" type="button" disabled={flow.busy} onclick={() => act(() => flow.giveBack(g.id))}>{$t('app.gift_return')}</button>
    </div>
  </Drawer>
{/if}

<style>
  .w-row:disabled {
    cursor: default;
  }
  .ok {
    color: var(--ok);
  }
  .mark {
    margin: 8px auto 0;
  }
  .two {
    display: grid;
    gap: 8px;
  }
</style>
