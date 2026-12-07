<script lang="ts">
  // Пополнение «Кошелька»: без суммы в адресе выбор суммы, с суммой способ оплаты и «Оплатить». Ручная касса
  // показывает реквизиты и «Я оплатил, проверить». Логика в model/topup.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { autopayChoice, TopupFlow } from '../../model/topup.svelte'
  import { featureOn } from '../../model/sections'
  import TopupAmount from './TopupAmount.svelte'
  import TopupMethod from './TopupMethod.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const flow = new TopupFlow({ ...app, t })
  const amount = $derived(Number(params.amount ?? 0))
  // Условия автоплатежа нужны до оплаты: грузятся, когда есть запомненный выбор тарифа.
  const pending = $derived(autopayChoice($me.status === 'ready' ? $me.data : null))
  $effect(() => flow.loadTerms(pending))
</script>

<main class="w-screen w-page">
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      <header class="w-head w-rise">
        <h1>{$t('app.topup_title')}</h1>
        {#if amount === 0 && featureOn(m.features, 'balance')}<p class="w-num">{$t('app.wallet_on_balance', { amount: money($t, m.balance, m.lang) })}</p>{/if}
      </header>
      {#if flow.manual}
        {@const id = flow.manual.payment_id}
        <section class="w-group details w-rise d1"><p>{flow.manual.details}</p></section>
        <div class="w-mainbar">
          <button class="w-btn w-tap" type="button" onclick={() => router.go(`/pay/${id}`)}>{$t('app.topup_check')}</button>
        </div>
      {:else if amount === 0}
        <TopupAmount me={m} />
      {:else}
        <TopupMethod me={m} {amount} {flow} />
      {/if}
    {/snippet}
  </Async>
</main>

<style>
  .details {
    padding: 16px;
  }
  .details p {
    font-size: 17px;
    line-height: 24px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
