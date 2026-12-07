<script lang="ts">
  // Пополнение: готовые суммы или своя, потом кассы. Stars видны только внутри Telegram (model/topup.svelte.ts).
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { money } from '../lib/texts'
  import { useApp } from './context'
  import { autopayChoice, MAX_RUB, ownAmount, TopupFlow, visibleGateways } from './model/topup.svelte'
  import Screen from './Screen.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me

  const amount = $derived(Number(params.amount ?? 0))
  let own = $state('')
  const flow = new TopupFlow({ ...app, t })
  // Автоплатёж: галка и условия, которые человек видит до оплаты. Предлагается, когда есть запомненный выбор тарифа.
  const pending = $derived(autopayChoice($me.status === 'ready' ? $me.data : null))
  $effect(() => flow.loadTerms(pending))
</script>

<Screen title={$t('app.topup_title')}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {#if flow.manual}
        <div class="card stack">
          <p class="details">{flow.manual.details}</p>
          <button class="btn wide" type="button" onclick={() => router.go(`/pay/${flow.manual?.payment_id}`)}>{$t('app.topup_check')}</button>
        </div>
      {:else if amount === 0}
        <div class="card stack">
          <h2>{$t('app.topup_amount')}</h2>
          <div class="presets">
            {#each m.topup_presets as p (p)}
              <button class="preset num" type="button" onclick={() => router.go(`/topup/${p}`)}>{money($t, p, m.lang)}</button>
            {/each}
          </div>
          <label class="stack">
            <span class="hint">{$t('app.topup_own')}</span>
            <input class="field num" inputmode="numeric" autocomplete="off" bind:value={own} placeholder="500" aria-invalid={own !== '' && ownAmount(own) === 0} />
          </label>
          {#if own !== '' && ownAmount(own) === 0}<p class="error" role="alert">{$t('app.topup_bad_amount', { max: MAX_RUB })}</p>{/if}
          <button class="btn wide" type="button" disabled={ownAmount(own) === 0} onclick={() => router.go(`/topup/${ownAmount(own)}`)}>{$t('app.connect_next')}</button>
        </div>
      {:else}
        {@const list = visibleGateways(m, tg !== null)}
        <div class="card stack">
          <h2>{$t('app.topup_gateways', { amount: money($t, amount, m.lang) })}</h2>
          {#if pending}
            <label class="agree">
              <input type="checkbox" bind:checked={flow.agree} disabled={flow.termsAmount === 0} />
              <span>{$t('app.autopay_label')}</span>
            </label>
            {#if flow.agree}<p class="hint terms">{flow.terms}</p>{/if}
          {/if}
          {#each list as g (g.name)}
            <button class="gw" type="button" disabled={flow.gatewayOff(m, g.name)} onclick={() => flow.create(g.name, amount, pending)}>{g.title}</button>
          {:else}
            <p class="hint">{$t('app.topup_no_gateways')}</p>
          {/each}
          {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
        </div>
      {/if}
    {/snippet}
  </Async>
</Screen>

<style>
  .presets {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 8px;
  }
  .preset,
  .gw {
    appearance: none;
    min-height: 54px;
    padding: 0 16px;
    border: 1.5px solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text);
    font: 650 17px/1 var(--font);
    text-align: left;
    cursor: pointer;
  }
  .preset:active,
  .gw:active:not(:disabled) {
    background: var(--surface-2);
  }
  .gw:disabled {
    opacity: 0.5;
  }
  .agree {
    display: flex;
    gap: 10px;
    align-items: center;
    font: 600 16px/1.3 var(--font);
  }
  .terms {
    overflow-wrap: anywhere;
  }
  .details {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
