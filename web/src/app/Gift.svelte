<script lang="ts">
  // Подарок: тариф, срок, оплата с баланса, одноразовая ссылка с QR и список своих подарков.
  import Async from '../lib/Async.svelte'
  import Qr from '../lib/Qr.svelte'
  import { actionKey, withKey } from '../lib/actionKey'
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
  import { date, money, traffic, devices } from '../lib/texts'
  import { createLoader } from '../lib/view'
  import type { GiftBuyResponse, TariffView } from '../lib/types.gen'
  import { useApp } from './context'
  import Screen from './Screen.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep, router, tg, win } = app
  const me = app.me

  const tariffs = createLoader(() => ep.tariffs())
  const gifts = createLoader(() => ep.gifts())
  const tariffId = $derived(Number(params.tariff ?? 0))
  const days = $derived(Number(params.days ?? 0))
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')
  const balance = $derived($me.status === 'ready' ? $me.data.balance : 0)

  const key = actionKey()
  let busy = $state(false)
  let failure = $state('')
  let bought = $state<GiftBuyResponse | null>(null)
  let copied = $state(false)

  const cheapest = (tr: TariffView) => Math.min(...tr.periods.map((p) => p.price))

  async function pay() {
    busy = true
    failure = ''
    try {
      bought = await withKey(key, (k) => ep.giftBuy(tariffId, days, k))
      await me.refresh()
      gifts.reload()
    } catch (e) {
      if (e instanceof ApiError && e.money) {
        router.go(`/topup/${e.money.missing}`)
      } else {
        failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
      }
    } finally {
      busy = false
    }
  }

  let returned = $state('')

  // Ссылка незабранного подарка показывается заново: код восстанавливает сервер.
  async function again(id: number) {
    failure = ''
    try {
      bought = await ep.giftShow(id)
    } catch (e) {
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    }
  }

  // Возврат незабранного подарка: деньги на баланс, ссылка перестаёт работать.
  async function giveBack(id: number) {
    failure = ''
    returned = ''
    try {
      const r = await ep.giftCancel(id)
      returned = money($t, r.refunded, lang)
      await me.refresh()
      gifts.reload()
    } catch (e) {
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    }
  }

  async function copy(text: string) {
    try {
      await win.navigator.clipboard.writeText(text)
      copied = true
      setTimeout(() => (copied = false), 2000)
    } catch {
      copied = false
    }
  }
</script>

<Screen title={$t('app.gift_title')}>
  {#if bought}
    <div class="card stack">
      <h2>{$t('app.gift_ready')}</h2>
      {#if bought.replayed}
        <p class="hint">{$t('app.gift_replayed')}</p>
      {:else}
        {@const shown = bought.link || bought.code}
        <p class="hint">{$t('app.gift_ready_hint', { date: date(bought.expires_at, lang) })}</p>
        <code class="link">{shown}</code>
        {#if bought.link}
          <div class="qr"><Qr value={bought.link} label={$t('app.gift_qr')} /></div>
        {/if}
        <button class="btn wide" type="button" onclick={() => copy(shown)}>{copied ? $t('app.connect_copied') : $t('app.connect_copy')}</button>
        {#if bought.link}
          <button class="btn wide soft" type="button" onclick={() => openChat(tg, win, 'https://t.me/share/url?url=' + encodeURIComponent(bought?.link ?? ''))}>{$t('app.ref_share')}</button>
        {/if}
      {/if}
    </div>
  {:else}
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(list)}
        {@const tr = list.tariffs.find((x) => x.id === tariffId)}
        {#if !tr}
          <p class="hint">{$t('app.gift_hint')}</p>
          <div class="stack">
            {#each list.tariffs as x (x.id)}
              <button class="card plan" type="button" onclick={() => router.go(`/gift/${x.id}`)}>
                <span class="name">{x.name}</span>
                <span class="hint">{$t('app.buy_limits', { traffic: traffic($t, x.traffic_bytes), devices: devices($t, x.devices) })}</span>
                <span class="from num">{$t('app.buy_from', { price: money($t, cheapest(x), lang) })}</span>
              </button>
            {/each}
          </div>
          <button class="btn wide soft" type="button" onclick={() => router.go('/gift/claim')}>{$t('app.gift_claim_open')}</button>
          <Async view={$gifts} retry={() => gifts.reload()} isEmpty={(d) => d.gifts.length === 0} emptyKey="app.empty">
            {#snippet children(g)}
              <h2 class="sub">{$t('app.gift_mine')}</h2>
              <ul class="mine">
                {#each g.gifts as x (x.id)}
                  <li class="card">
                    <b>{$t('app.gift_line', { tariff: x.tariff, days: x.days })}</b>
                    <span class="num">{money($t, x.price, lang)}</span>
                    <span class="hint">{$t('app.gift_status_' + x.status)}{x.status === 'open' ? ', ' + $t('app.gift_until', { date: date(x.expires_at, lang) }) : ''}</span>
                    {#if x.status === 'open'}
                      <span class="acts">
                        <button class="btn soft" type="button" onclick={() => again(x.id)}>{$t('app.gift_show')}</button>
                        <button class="btn soft" type="button" onclick={() => giveBack(x.id)}>{$t('app.gift_return')}</button>
                      </span>
                    {/if}
                  </li>
                {/each}
              </ul>
              {#if returned}<p class="ok" role="status">{$t('app.gift_returned', { amount: returned })}</p>{/if}
              {#if failure}<p class="error" role="alert">{failure}</p>{/if}
            {/snippet}
          </Async>
        {:else if days === 0}
          <div class="card stack">
            <h2>{tr.name}</h2>
            <h2 class="sub">{$t('app.buy_period_title')}</h2>
            {#each tr.periods as p (p.days)}
              <button class="period" type="button" onclick={() => router.go(`/gift/${tr.id}/${p.days}`)}>
                <span>{$t('app.buy_days', { days: p.days })}</span>
                <b class="num">{money($t, p.price, lang)}</b>
              </button>
            {/each}
          </div>
        {:else}
          {@const p = tr.periods.find((x) => x.days === days)}
          <div class="card stack">
            <h2>{tr.name}, {$t('app.buy_days', { days })}</h2>
            {#if p}
              <dl class="sum">
                <div><dt>{$t('app.buy_price')}</dt><dd class="num">{money($t, p.price, lang)}</dd></div>
                <div><dt>{$t('app.buy_balance')}</dt><dd class="num">{money($t, balance, lang)}</dd></div>
                {#if p.price > balance}
                  <div class="miss"><dt>{$t('app.buy_missing')}</dt><dd class="num">{money($t, p.price - balance, lang)}</dd></div>
                {/if}
              </dl>
              <button class="btn wide" type="button" disabled={busy} onclick={pay}>
                {p.price > balance ? $t('app.buy_topup_diff', { amount: money($t, p.price - balance, lang) }) : $t('app.gift_pay')}
              </button>
            {/if}
            {#if failure}<p class="error" role="alert">{failure}</p>{/if}
          </div>
        {/if}
      {/snippet}
    </Async>
  {/if}
</Screen>

<style>
  .plan {
    appearance: none;
    display: flex;
    flex-direction: column;
    gap: 4px;
    width: 100%;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .plan:active {
    background: var(--surface-2);
  }
  .name {
    font-size: 19px;
    font-weight: 700;
  }
  .from {
    margin-top: 6px;
    font-weight: 650;
    color: var(--accent);
  }
  .sub {
    margin-top: 8px;
  }
  .period {
    appearance: none;
    display: flex;
    justify-content: space-between;
    align-items: center;
    min-height: 52px;
    padding: 0 16px;
    border: 1.5px solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text);
    font: 500 16px/1 var(--font);
    cursor: pointer;
  }
  .period:active {
    background: var(--surface-2);
  }
  .sum {
    margin: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .sum div {
    display: flex;
    justify-content: space-between;
    padding: 10px 0;
    border-bottom: 1px solid var(--line);
  }
  .sum dt {
    color: var(--hint);
  }
  .sum dd {
    margin: 0;
    font-weight: 650;
  }
  .sum .miss dd {
    color: var(--danger);
  }
  .link {
    font: 500 14px/1.4 var(--mono);
    overflow-wrap: anywhere;
    user-select: all;
  }
  .qr {
    width: min(100%, 240px);
    margin: 0 auto;
  }
  .mine {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .mine li {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 2px 12px;
  }
  .acts {
    flex-basis: 100%;
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }
  .ok {
    color: var(--ok);
    font-weight: 650;
  }
  .mine .hint {
    flex-basis: 100%;
  }
</style>
