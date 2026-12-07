<script lang="ts">
  // Платный пробный вида «Карта»: карта пробного с днями и ценой, лента тарифов и сетка срока того, что включится
  // после него, нижняя кнопка с ценой. Не хватает денег: пополнение на разницу (model/trial.svelte.ts).
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { money, plural } from '../../../lib/texts'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { pickOf } from '../../model/terms'
  import { PaidTrial } from '../../model/trial.svelte'
  import Bar from './Bar.svelte'
  import Block from './Block.svelte'
  import Card from './Card.svelte'
  import { monogram } from './format'
  import Page from './Page.svelte'
  import Rail from './Rail.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { ep } = app
  const me = app.me
  const tariffs = createLoader(() => ep.tariffs())
  const flow = new PaidTrial({ ...app, t })

  let tariff = $state(0)
  let days = $state(0)
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(m?.lang ?? 'ru')
  const offer = $derived(m?.paid_trial ?? null)
  const list = $derived($tariffs.status === 'ready' ? $tariffs.data.tariffs : [])
  const pick = $derived(pickOf(list, tariff || Number(params.tariff ?? 0), days || Number(params.days ?? 0), 0))
</script>

<Page title={$t('app.trial_title')} back flow>
  {#if m && offer}
    <div class="solo rise d1">
      <Card material="brand" seed={5} class="deal" shine>
        <span class="top"><span class="mark">{monogram(m.app_name)}</span><span class="brand">{m.app_name}</span><span class="tier">{$t('app.sub_trial')}</span></span>
        <span></span>
        <span class="foot">
          <span>
            <span class="days num">{offer.days}<small>{plural(offer.days, $t('app.days_forms').split('|'))}</small></span>
            <span class="until">{$t('app.card_for', { price: money($t, offer.price, lang) })}</span>
          </span>
        </span>
      </Card>
    </div>
    <Async view={$tariffs} retry={() => tariffs.reload()} isEmpty={(d) => d.tariffs.length === 0} emptyKey="app.buy_empty">
      {#snippet children(data)}
        {#if pick}
          <Block title={$t('app.card_after_trial')} class="d2">
            <Rail tariffs={data.tariffs} value={pick.tariff.id} brand={m.app_name} {lang} label={$t('app.card_after_trial')} onpick={(id) => (tariff = id)} />
          </Block>
          <Block title={$t('app.trial_period_title')} class="d3">
            <Terms periods={pick.tariff.periods} value={pick.days} {lang} label={$t('app.trial_period_title')} onpick={(d) => (days = d)} />
            <p class="note">{$t('app.trial_after', { tariff: pick.tariff.name, days: pick.days })}</p>
          </Block>
        {/if}
      {/snippet}
    </Async>
  {:else if m}
    <p class="note rise d1">{$t('app.trial_unavailable')}</p>
  {/if}
</Page>

{#if offer}
  <Bar>
    {#if pick}<p class="sum">{$t('app.trial_confirm', { days: offer.days, tariff: pick.tariff.name })}</p>{/if}
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <button class="btn wide" type="button" disabled={!pick || flow.busy} onclick={() => pick && flow.pay(pick.tariff.id, pick.days, offer.price)}>
      {$t('app.trial_pay', { price: money($t, offer.price, lang) })}
    </button>
  </Bar>
{/if}

<style>
  .solo {
    margin-top: 20px;
    padding: 0 6px;
  }
  .solo :global(.plate) {
    aspect-ratio: 2;
  }
  .note {
    margin: 12px 4px 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
    text-wrap: pretty;
  }
  .sum {
    margin: 0 4px 4px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .error {
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
