<script lang="ts">
  // Промокод: ввод, результат (деньги или дни) или ошибка с кодом (model/promo.svelte.ts).
  import { useT } from '../lib/context'
  import { money } from '../lib/texts'
  import { useApp } from './context'
  import { langOf } from './model/fail'
  import { PromoFlow } from './model/promo.svelte'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const lang = $derived(langOf($me))
  const flow = new PromoFlow({ ...app, t })

  function apply(ev: Event) {
    ev.preventDefault()
    void flow.apply()
  }
</script>

<Screen title={$t('app.promo_title')}>
  <form class="card stack" onsubmit={apply}>
    <label class="stack">
      <span class="hint">{$t('app.promo_label')}</span>
      <input class="field code" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="64" bind:value={flow.code} />
    </label>
    <button class="btn wide" type="submit" disabled={!flow.ready}>{$t('app.promo_apply')}</button>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    {#if flow.result}
      {@const result = flow.result}
      <p class="ok" role="status">
        {result.kind === 'money' ? $t('app.promo_money', { amount: money($t, result.value, lang) }) : $t('app.promo_days', { days: result.value })}
      </p>
    {/if}
  </form>
</Screen>

<style>
  .code {
    font-family: var(--mono);
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  .ok {
    color: var(--ok);
    font-weight: 650;
  }
</style>
