<script lang="ts">
  // Подарок вида «Карта»: тот же выбор, что у покупки (лента карт и сетка срока), оплата с баланса, свои подарки
  // и «У меня есть подарок». Куплен: карта подарка со ссылкой и QR (GiftReady). Действия в model/gift.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { money, traffic } from '../../../lib/texts'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { missing, periodOf } from '../../model/buy.svelte'
  import { GiftFlow } from '../../model/gift.svelte'
  import { bestSaving, pickOf } from '../../model/terms'
  import Bar from './Bar.svelte'
  import Block from './Block.svelte'
  import { around, MARK, termText } from './format'
  import GiftMine from './GiftMine.svelte'
  import GiftReady from './GiftReady.svelte'
  import Icon from './Icon.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Rail from './Rail.svelte'
  import Row from './Row.svelte'
  import Seg from './Seg.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep, router } = app
  const me = app.me
  const tariffs = createLoader(() => ep.tariffs())
  const gifts = createLoader(() => ep.gifts())
  const flow = new GiftFlow({ ...app, t }, gifts)

  let tariff = $state(0)
  let days = $state(0)
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(m?.lang ?? 'ru')
  const balance = $derived(m?.balance ?? 0)
  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const pick = $derived(pickOf(list, tariff || Number(params.tariff ?? 0), days || Number(params.days ?? 0), 0))
  const price = $derived(pick ? (periodOf(pick.tariff, pick.days)?.price ?? 0) : 0)
  const short = $derived(missing(price, balance))
  const sum = $derived(pick ? around($t('app.card_pick_sum', { tariff: MARK, term: termText($t, pick.days) })) : null)
</script>

{#if flow.bought}
  <GiftReady bought={flow.bought} {lang} brand={m?.app_name ?? ''} />
{:else}
  <Page title={$t('app.card_plans_title')} back flow>
    <Seg items={[{ key: 'me', text: $t('app.card_for_me') }, { key: 'gift', text: $t('app.card_as_gift') }]} value="gift" label={$t('app.card_whom')} onpick={() => router.go('/buy')} />
    <p class="lead rise d1">{$t('app.gift_hint')}</p>
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(data)}
        {#if pick && m}
          {@const best = bestSaving(pick.tariff.periods)}
          <Rail tariffs={data.tariffs} value={pick.tariff.id} brand={m.app_name} {lang} label={$t('app.buy_title')} onpick={(id) => (tariff = id)} />
          <p class="perks rise d2"><Icon name="infinity" size={16} />{$t('app.card_traffic', { traffic: traffic($t, pick.tariff.traffic_bytes) })}</p>
          <Block title={$t('app.buy_period_title')} note={best > 0 ? $t('app.card_save_upto', { n: best }) : ''} class="d3">
            <Terms periods={pick.tariff.periods} value={pick.days} {lang} label={$t('app.buy_period_title')} onpick={(d) => (days = d)} />
          </Block>
          <Block title={$t('app.pay_title')} class="d4">
            <List>
              <Row icon="wallet" title={$t('app.card_from_balance')} sub={$t('app.card_on_balance', { amount: money($t, balance, lang) })} subWarn={short > 0 ? $t('app.card_short', { amount: money($t, short, lang) }) : ''} />
            </List>
            {#if short > 0}<p class="note">{$t('app.card_topup_next')}</p>{/if}
          </Block>
        {/if}
      {/snippet}
    </Async>
    <Block class="d4">
      <List>
        <Row icon="gift" title={$t('app.gift_claim_open')} sub={$t('app.card_claim_row_hint')} chev onclick={() => router.go('/gift/claim')} />
      </List>
    </Block>
    <GiftMine {gifts} {flow} {lang} />
  </Page>

  <Bar>
    {#if pick && sum}
      <p class="sum">
        <span>{sum[0]}<b>{pick.tariff.name}</b>{sum[1]}</span>
        <span class="num">{$t('app.card_total', { price: money($t, price, lang) })}</span>
      </p>
    {/if}
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <button class="btn wide" type="button" disabled={!pick || !price || flow.busy} onclick={() => pick && flow.pay(pick.tariff.id, pick.days)}>
      {short > 0 ? $t('app.buy_topup_diff', { amount: money($t, short, lang) }) : $t('app.gift_pay')}
    </button>
  </Bar>
{/if}

<style>
  .lead {
    margin-top: 12px;
    color: var(--hint);
    font: 400 15px/21px var(--font);
    text-wrap: pretty;
  }
  .perks {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 6px;
    margin-top: -18px;
    color: var(--hint);
    font: 500 13px/18px var(--font);
  }
  .note {
    margin: 8px 4px 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .sum {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    margin: 0 4px 4px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .sum b {
    color: var(--text);
    font-weight: 500;
  }
  .error {
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
