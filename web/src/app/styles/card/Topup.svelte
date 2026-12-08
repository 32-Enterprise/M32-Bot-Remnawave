<script lang="ts">
  // Пополнение вида «Карта» одним экраном: сумма (готовые полосой ячеек или своя), способ оплаты списком с отметкой, согласие
  // на автоплатёж, нижняя кнопка. Сумма из адреса (недостача при покупке) уже выбрана. Счёт и окна оплаты
  // в model/topup.svelte.ts, ручная касса показывает реквизиты здесь же.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { autopayChoice, MAX_RUB, ownAmount, TopupFlow, visibleGateways } from '../../model/topup.svelte'
  import Bar from './Bar.svelte'
  import Block from './Block.svelte'
  import { gatewayIcon } from './format'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const flow = new TopupFlow({ ...app, t })

  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(m?.lang ?? 'ru')
  const pending = $derived(autopayChoice(m))
  $effect(() => flow.loadTerms(pending))

  const asked = $derived(Number(params.amount ?? 0))
  const chips = $derived.by(() => {
    const p = m?.topup_presets ?? []
    return asked > 0 && !p.includes(asked) ? [asked, ...p] : p
  })
  let chosen = $state(0)
  let own = $state('')
  let gw = $state('')
  const amount = $derived(own !== '' ? ownAmount(own) : chosen || asked || chips[0] || 0)
  const gateways = $derived(m ? visibleGateways(m, tg !== null) : [])
  const gate = $derived(gateways.find((g) => g.name === gw && m && !flow.gatewayOff(m, g.name)) ?? gateways.find((g) => m && !flow.gatewayOff(m, g.name)))
</script>

<Page title={$t('app.topup_title')} back flow>
  {#if m}
    <p class="lead rise d1">{$t('app.card_on_balance', { amount: money($t, m.balance, lang) })}</p>
    {#if flow.manual}
      <Block class="d2">
        <p class="details">{flow.manual.details}</p>
      </Block>
    {:else}
      <Block title={$t('app.card_amount')} class="d2">
        <div class="chips" role="radiogroup" aria-label={$t('app.card_amount')}>
          {#each chips as c (c)}
            {@const on = own === '' && amount === c}
            <button class="chip num" class:on type="button" role="radio" aria-checked={on} onclick={() => ((chosen = c), (own = ''))}>{money($t, c, lang)}</button>
          {/each}
        </div>
        <input class="field num own" inputmode="numeric" autocomplete="off" placeholder={$t('app.card_own_amount')} aria-label={$t('app.topup_own')} bind:value={own} aria-invalid={own !== '' && ownAmount(own) === 0} />
        {#if own !== '' && ownAmount(own) === 0}<p class="error" role="alert">{$t('app.topup_bad_amount', { max: MAX_RUB })}</p>{/if}
      </Block>

      <Block title={$t('app.card_pay_method')} class="d3">
        {#if gateways.length > 0}
          <List role="radiogroup" label={$t('app.card_pay_method')}>
            {#each gateways as g (g.name)}
              <Row icon={gatewayIcon(g.name)} title={g.title} radio checked={gate?.name === g.name} disabled={flow.gatewayOff(m, g.name)} onclick={() => (gw = g.name)} />
            {/each}
          </List>
        {:else}
          <p class="note">{$t('app.topup_no_gateways')}</p>
        {/if}
        {#if pending}
          <label class="agree">
            <input type="checkbox" bind:checked={flow.agree} disabled={flow.termsAmount === 0} />
            <span>{$t('app.autopay_label')}</span>
          </label>
          {#if flow.agree}<p class="note">{flow.terms}</p>{/if}
        {/if}
      </Block>
    {/if}
  {/if}
</Page>

<Bar>
  {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  {#if flow.manual}
    <button class="btn wide" type="button" onclick={() => router.go(`/pay/${flow.manual?.payment_id}`)}>{$t('app.topup_check')}</button>
  {:else}
    <button class="btn wide" type="button" disabled={!amount || !gate || flow.busy} onclick={() => gate && flow.create(gate.name, amount, pending)}>
      {$t('app.buy_topup_diff', { amount: money($t, amount, lang) })}
    </button>
  {/if}
</Bar>

<style>
  .lead {
    margin-top: 8px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
  /* Готовые суммы полосой ячеек через линию, как клавиши: выбранная залита. */
  .chips {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    margin-top: 8px;
    overflow: hidden;
    border-radius: 14px;
    box-shadow: inset 0 0 0 1px var(--line);
  }
  .chip {
    height: 52px;
    padding: 0 8px;
    border: 0;
    background: transparent;
    color: var(--text);
    font: 500 16px/1 var(--font);
    letter-spacing: -0.01em;
    cursor: pointer;
    touch-action: manipulation;
    transition: background-color 0.2s, color 0.2s;
  }
  .chip + .chip {
    box-shadow: inset 1px 0 0 var(--line);
  }
  .chip:active {
    background: var(--press);
  }
  .chip.on {
    background: var(--text);
    color: var(--bg);
    box-shadow: none;
  }
  .own {
    width: 100%;
    margin-top: 12px;
    padding: 0 16px;
  }
  .details {
    padding: 16px;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
    font: 400 15px/21px var(--font);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .agree {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 48px;
    margin-top: 8px;
    padding: 0;
    font: 500 15px/20px var(--font);
  }
  .agree input {
    width: 22px;
    height: 22px;
    accent-color: var(--accent);
  }
  .note {
    margin: 8px 0 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .error {
    margin-top: 8px;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
