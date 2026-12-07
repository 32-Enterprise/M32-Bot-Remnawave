<script lang="ts">
  // Сумма пополнения: готовые суммы плитками или своя в поле, внизу «Пополнить на …» ведёт к способу оплаты.
  // Своя сумма проверяется моделью (model/topup.svelte.ts).
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { MAX_RUB, ownAmount } from '../../model/topup.svelte'
  import { moneyParts } from './format'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const { router } = useApp()
  let picked = $state(0)
  let own = $state('')
  const bad = $derived(own !== '' && ownAmount(own) === 0)
  const sum = $derived(own !== '' ? ownAmount(own) : picked)
  const affix = $derived(moneyParts($t, 0, me.lang))

  function pick(p: number) {
    picked = p
    own = ''
  }
</script>

<h2 class="w-q">{$t('app.wallet_q_amount')}</h2>
<div class="w-opts sums w-rise d1" role="radiogroup" aria-label={$t('app.wallet_q_amount')}>
  {#each me.topup_presets as p (p)}
    {@const on = own === '' && picked === p}
    <button class="w-opt w-tap" class:on type="button" role="radio" aria-checked={on} onclick={() => pick(p)}>
      <b class="w-num">{money($t, p, me.lang)}</b>
    </button>
  {/each}
</div>
<label class="w-group w-input w-gap w-rise d2" class:bad>
  <span class="cap">{$t('app.topup_own')}</span>
  <span class="line">
    {#if affix.before}<span class="affix">{affix.before}</span>{/if}
    <input class="w-num" inputmode="numeric" autocomplete="off" placeholder="0" bind:value={own} aria-invalid={bad} style:width="{Math.max(own.length, 1)}ch" />
    {#if affix.after}<span class="affix">{affix.after}</span>{/if}
  </span>
</label>
{#if bad}<p class="w-error" role="alert">{$t('app.topup_bad_amount', { max: MAX_RUB })}</p>{/if}
<div class="w-mainbar">
  <button class="w-btn w-tap" type="button" disabled={sum === 0} onclick={() => router.go(`/topup/${sum}`)}>
    {sum > 0 ? $t('app.buy_topup_diff', { amount: money($t, sum, me.lang) }) : $t('app.connect_next')}
  </button>
</div>

<style>
  .sums .w-opt {
    min-height: 64px;
    justify-content: center;
  }
  .sums b {
    margin-top: 0;
  }
  .line {
    display: flex;
    align-items: baseline;
    white-space: pre;
  }
  .line input {
    max-width: 100%;
  }
  .affix {
    font-size: 24px;
    line-height: 36px;
    font-weight: 600;
    color: var(--hint);
  }
</style>
