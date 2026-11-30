<script lang="ts">
  // Платный пробный период: тариф, который включится после него, срок и оплата с баланса.
  // Не хватает денег: выбор запоминает сервер, дальше пополнение на разницу.
  import Async from '../lib/Async.svelte'
  import { actionKey, withKey } from '../lib/actionKey'
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { devices, money, traffic } from '../lib/texts'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import Screen from './Screen.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep, router } = app
  const me = app.me

  const tariffs = createLoader(() => ep.tariffs())
  const tariffId = $derived(Number(params.tariff ?? 0))
  const days = $derived(Number(params.days ?? 0))
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')
  const offer = $derived($me.status === 'ready' ? $me.data.paid_trial : null)

  const key = actionKey()
  let busy = $state(false)
  let failure = $state('')

  async function pay() {
    if (!offer) return
    const price = offer.price
    busy = true
    failure = ''
    try {
      await withKey(key, (k) => ep.paidTrial(tariffId, days, price, k))
      await me.refresh()
      router.go('/connect')
    } catch (e) {
      if (e instanceof ApiError && e.money) {
        router.go(`/topup/${e.money.missing}`)
      } else {
        failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
        // Цена пробного изменилась: сервер ничего не списал, на кнопке появится новая цена.
        if (e instanceof ApiError && e.code === 'E3016') await me.refresh()
      }
    } finally {
      busy = false
    }
  }
</script>

<Screen title={$t('app.trial_title')}>
  <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
    {#snippet children(list)}
      {@const tr = list.tariffs.find((x) => x.id === tariffId)}
      {#if !offer}
        <div class="card stack"><p class="hint">{$t('app.trial_unavailable')}</p></div>
      {:else if !tr}
        <div class="stack">
          <p class="hint">{$t('app.trial_intro', { price: money($t, offer.price, lang), days: offer.days })}</p>
          {#each list.tariffs as x (x.id)}
            <button class="card plan" type="button" onclick={() => router.go(`/trial/${x.id}`)}>
              <span class="name">{x.name}</span>
              <span class="hint">{$t('app.buy_limits', { traffic: traffic($t, x.traffic_bytes), devices: devices($t, x.devices) })}</span>
            </button>
          {/each}
        </div>
      {:else if days === 0}
        <div class="card stack">
          <h2>{tr.name}</h2>
          <h2 class="sub">{$t('app.trial_period_title')}</h2>
          {#each tr.periods as p (p.days)}
            <button class="period" type="button" onclick={() => router.go(`/trial/${tr.id}/${p.days}`)}>
              <span>{$t('app.buy_days', { days: p.days })}</span>
              <b class="num">{money($t, p.price, lang)}</b>
            </button>
          {/each}
        </div>
      {:else}
        <div class="card stack">
          <h2>{$t('app.trial_confirm', { days: offer.days, tariff: tr.name })}</h2>
          <p class="hint">{$t('app.trial_after', { tariff: tr.name, days })}</p>
          <button class="btn wide" type="button" disabled={busy} onclick={pay}>{$t('app.trial_pay', { price: money($t, offer.price, lang) })}</button>
          {#if failure}<p class="error" role="alert">{failure}</p>{/if}
        </div>
      {/if}
    {/snippet}
  </Async>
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
</style>
