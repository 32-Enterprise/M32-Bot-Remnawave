<script lang="ts">
  // Подписка, вторая половина: автоплатёж, ждущая смена тарифа с отменой и докупка трафика и места.
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import type { SubActions } from '../../model/sub.svelte'
  import Block from './Block.svelte'
  import List from './List.svelte'
  import Row from './Row.svelte'

  interface Props {
    m: MeResponse
    act: SubActions
  }
  let { m, act }: Props = $props()
  const t = useT()
  const next = $derived(m.sub?.next ?? null)
</script>

{#if m.recurring.consent}
  {@const c = m.recurring.consent}
  {@const pr = c.can_confirm ? c.proposal : null}
  <Block title={$t('app.autopay_title')} class="d4">
    <div class="box">
      <p class="p">{$t('app.autopay_' + (c.status === 'active' ? 'on' : 'paused_' + c.why), { tariff: pr?.tariff ?? c.tariff, amount: money($t, pr?.amount ?? c.amount, m.lang), days: pr?.days ?? c.days })}</p>
      {#if pr}
        <button class="btn wide" type="button" disabled={act.busy} onclick={() => act.confirmAutopay(pr.tariff_id, pr.amount)}>{$t('app.autopay_confirm')}</button>
      {/if}
      <button class="btn soft wide" type="button" disabled={act.busy} onclick={() => act.autopayOff()}>{$t('app.autopay_off')}</button>
    </div>
  </Block>
{/if}

{#if next}
  <Block class="d4">
    <div class="box next">
      <p class="p">{$t(next.gift ? 'app.sub_next_gift' : 'app.sub_next', { date: date(next.starts_at, m.lang), tariff: next.tariff })}</p>
      {#if !next.gift}
        <button class="btn soft wide" type="button" onclick={() => (act.asking = 'cancel')}>{$t('app.sub_cancel')}</button>
      {/if}
    </div>
  </Block>
{/if}

{#if m.addons.traffic.length > 0 || m.addons.device_price > 0}
  <Block title={$t('app.sub_addons')} class="d4">
    <List>
      {#each m.addons.traffic as p (p.gb)}
        <Row icon="download" title={$t('app.sub_add_traffic', { gb: p.gb })} value={money($t, p.price, m.lang)} disabled={act.busy} onclick={() => act.buyTraffic(p.gb)} />
      {/each}
      {#if m.addons.device_price > 0}
        <Row icon="plus" title={$t('app.sub_add_device')} value={money($t, m.addons.device_price, m.lang)} disabled={act.busy} onclick={() => act.buyDevice()} />
      {/if}
    </List>
    <p class="note">{$t('app.sub_addons_hint')}</p>
  </Block>
{/if}

<style>
  .box {
    display: grid;
    gap: 8px;
    padding: 16px;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
  }
  .next {
    box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--accent) 45%, transparent);
  }
  .p {
    margin: 0 0 8px;
    font: 400 15px/20px var(--font);
    text-wrap: pretty;
  }
  .note {
    margin: 12px 4px 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
    text-wrap: pretty;
  }
</style>
