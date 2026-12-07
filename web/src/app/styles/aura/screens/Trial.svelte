<script lang="ts">
  // Платный пробный период одним экраном: тариф и срок, что включатся после него, внизу итог и оплата с баланса.
  // Не хватает денег: выбор запоминает сервер, дальше пополнение на разницу (model/trial.svelte.ts).
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { buyChoice } from '../../../model/choice'
  import { langOf } from '../../../model/fail'
  import { PaidTrial } from '../../../model/trial.svelte'
  import PlanOpts from '../buy/PlanOpts.svelte'
  import TermGrid from '../buy/TermGrid.svelte'
  import Page from '../ui/Page.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const me = app.me
  const flow = new PaidTrial({ ...app, t })
  const tariffs = createLoader(() => app.ep.tariffs())

  let picked = $state<{ tariff: number; days: number } | null>(null)
  const want = $derived(picked ?? { tariff: Number(params.tariff ?? 0), days: Number(params.days ?? 0) })
  const lang = $derived(langOf($me))
  const offer = $derived($me.status === 'ready' ? $me.data.paid_trial : null)
  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const choice = $derived(buyChoice(list, null, want.tariff, want.days))
</script>

{#snippet hint()}
  {#if offer}{$t('app.trial_intro', { price: money($t, offer.price, lang), days: offer.days })}{/if}
{/snippet}

{#snippet dock()}
  {#if choice && offer}
    <p class="sum">{$t('app.trial_confirm', { days: offer.days, tariff: choice.tariff.name })}</p>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <button class="btn wide" type="button" disabled={flow.busy} onclick={() => choice && offer && flow.pay(choice.tariff.id, choice.period.days, offer.price)}>
      {$t('app.trial_pay', { price: money($t, offer.price, lang) })}
    </button>
  {/if}
{/snippet}

<Page title={$t('app.trial_title')} {hint} dock={choice && offer ? dock : undefined}>
  {#if !offer}
    <p class="au-note">{$t('app.trial_unavailable')}</p>
  {:else}
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(data)}
        {#if choice}
          <h2 class="au-sec small">{$t('app.buy_title')}</h2>
          <div class="au-rise au-d2">
            <PlanOpts tariffs={data.tariffs} selected={choice.tariff.id} {lang} onpick={(id) => (picked = { tariff: id, days: choice?.period.days ?? 0 })} />
          </div>
          <h2 class="au-sec small">{$t('app.trial_period_title')}</h2>
          <div class="au-rise au-d3">
            <TermGrid tariff={choice.tariff} selected={choice.period.days} {lang} onpick={(days) => choice && (picked = { tariff: choice.tariff.id, days })} />
          </div>
          <p class="au-note">{$t('app.trial_after', { tariff: choice.tariff.name, days: choice.period.days })}</p>
        {/if}
      {/snippet}
    </Async>
  {/if}
</Page>

<style>
  .sum {
    margin: 0 4px 10px;
    font-size: 14px;
    color: var(--hint);
  }
  .error {
    margin: 0 4px 10px;
  }
</style>
