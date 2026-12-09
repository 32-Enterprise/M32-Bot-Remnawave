<script lang="ts">
  // Пополнение: готовые суммы одной полосой или своя, дальше способ оплаты списком на выбор, согласие на автоплатёж
  // и внизу «Оплатить». Ручная касса показывает реквизиты. Логика в model/topup.svelte.ts.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { MeResponse } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { autopayChoice, MAX_RUB, ownAmount, TopupFlow, visibleGateways } from '../../../model/topup.svelte'
  import Page from '../ui/Page.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const flow = new TopupFlow({ ...app, t })

  const amount = $derived(Number(params.amount ?? 0))
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const pending = $derived(autopayChoice(m))
  const list = $derived(m ? visibleGateways(m, tg !== null) : [])
  let own = $state('')
  let chosen = $state('')
  const gw = $derived(list.some((g) => g.name === chosen) ? chosen : (list[0]?.name ?? ''))
  $effect(() => flow.loadTerms(pending))

  const bad = $derived(own !== '' && ownAmount(own) === 0)
  const off = (data: MeResponse) => !gw || flow.gatewayOff(data, gw)
</script>

{#snippet hint()}
  {#if amount > 0 && m}{$t('app.topup_gateways', { amount: money($t, amount, m.lang) })}{:else if m}{$t('app.aura_balance_is', { balance: money($t, m.balance, m.lang) })}{/if}
{/snippet}

{#snippet dock()}
  {#if m}
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <button class="btn wide" type="button" disabled={off(m)} onclick={() => flow.create(gw, amount, pending)}>{$t('app.aura_pay', { price: money($t, amount, m.lang) })}</button>
  {/if}
{/snippet}

<Page title={$t('app.topup_title')} {hint} dock={amount > 0 && !flow.manual && list.length > 0 ? dock : undefined}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(data)}
      {#if flow.manual}
        <div class="au-group details au-rise au-d1">
          <p>{flow.manual.details}</p>
        </div>
        <button class="btn wide check" type="button" onclick={() => router.go(`/pay/${flow.manual?.payment_id}`)}>{$t('app.topup_check')}</button>
      {:else if amount === 0}
        <h2 class="au-sec small">{$t('app.topup_amount')}</h2>
        <div class="presets au-rise au-d1">
          {#each data.topup_presets as p (p)}
            <button class="preset num" type="button" onclick={() => router.go(`/topup/${p}`)}>{money($t, p, data.lang)}</button>
          {/each}
        </div>
        <h2 class="au-sec small"><label for="own">{$t('app.topup_own')}</label></h2>
        <div class="own au-rise au-d2">
          <input id="own" class="field num" inputmode="numeric" autocomplete="off" bind:value={own} placeholder="500" aria-invalid={bad} />
          <button class="btn" type="button" disabled={ownAmount(own) === 0} onclick={() => router.go(`/topup/${ownAmount(own)}`)}>{$t('app.connect_next')}</button>
        </div>
        {#if bad}<p class="au-note error" role="alert">{$t('app.topup_bad_amount', { max: MAX_RUB })}</p>{/if}
      {:else if list.length === 0}
        <p class="au-note">{$t('app.topup_no_gateways')}</p>
      {:else}
        {#if pending}
          <h2 class="au-sec small">{$t('app.autopay_title')}</h2>
          <button class="au-group au-row compact" type="button" role="switch" aria-checked={flow.agree} disabled={flow.termsAmount === 0} onclick={() => (flow.agree = !flow.agree)}>
            <span class="txt"><span class="t">{$t('app.autopay_label')}</span></span>
            <i class="au-switch" class:on={flow.agree} aria-hidden="true"></i>
          </button>
          {#if flow.agree}<p class="au-note terms">{flow.terms}</p>{/if}
        {/if}
        <h2 class="au-sec small">{$t('app.aura_pay_method')}</h2>
        <div class="au-group compact au-rise au-d1" role="radiogroup" aria-label={$t('app.aura_pay_method')}>
          {#each list as g (g.name)}
            {@const no = flow.agree && !data.recurring.gateways.includes(g.name)}
            <button class="au-row gw" class:off={no} type="button" role="radio" aria-checked={g.name === gw} disabled={no} onclick={() => (chosen = g.name)}>
              <i class="au-radio" class:on={g.name === gw} aria-hidden="true"></i>
              <span class="txt"><span class="t">{g.title}</span></span>
            </button>
          {/each}
        </div>
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  /* Готовые суммы полосой (много сумм: в две строки, последняя тянется): нажатие сразу ведёт к способу оплаты. */
  .presets {
    display: flex;
    flex-wrap: wrap;
    gap: 1px;
    overflow: hidden;
    border-radius: var(--au-r-ctl);
    background: var(--au-hair);
    box-shadow: 0 0 0 1px var(--au-hair);
  }
  .preset {
    appearance: none;
    flex: 1 1 80px;
    height: 56px;
    padding: 0 4px;
    border: 0;
    background: var(--surface);
    color: var(--text);
    font: 600 16px/1 var(--font);
    letter-spacing: -0.01em;
    white-space: nowrap;
    cursor: pointer;
    touch-action: manipulation;
  }
  .preset:active {
    background: var(--au-tint);
  }
  .own {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .own .field {
    flex: 1;
    min-width: 0;
  }
  .own .btn {
    width: auto;
    padding: 0 20px;
  }
  .details {
    padding: 16px;
  }
  .details p {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: 15px;
    line-height: 1.5;
  }
  .check {
    margin-top: 16px;
  }
  .terms {
    overflow-wrap: anywhere;
  }
  .error {
    margin: 0 4px 10px;
  }
  .off .t {
    opacity: 0.5;
  }
  .gw + .gw::before {
    left: 50px;
  }
</style>
