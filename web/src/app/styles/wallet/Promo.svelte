<script lang="ts">
  // Промокод «Кошелька»: код крупно в группе, «Применить» внизу, результат строкой с отметкой (деньги или дни),
  // ошибка с кодом. Логика в model/promo.svelte.ts.
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { langOf } from '../../model/fail'
  import { PromoFlow } from '../../model/promo.svelte'
  import I from './I.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const lang = $derived(langOf($me))
  const flow = new PromoFlow({ ...app, t })

  async function apply(ev: Event) {
    ev.preventDefault()
    await flow.apply()
    if (flow.result) haptic(app.tg, 'success')
  }
</script>

<main class="w-screen w-page">
  <header class="w-head w-rise">
    <h1>{$t('app.promo_title')}</h1>
    <p>{$t('app.wallet_promo_hint')}</p>
  </header>
  <form onsubmit={apply}>
    <label class="w-group w-input w-rise d1" class:bad={!!flow.failure}>
      <span class="cap">{$t('app.promo_label')}</span>
      <input class="code" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="64" bind:value={flow.code} aria-invalid={!!flow.failure} />
    </label>
    {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
    {#if flow.result}
      {@const r = flow.result}
      <section class="w-group w-gap w-rise" role="status">
        <div class="w-row big">
          <span class="w-sq lg" style:--c="var(--w-sq-green)"><I name="check" /></span>
          <span class="w-t">
            <b class="wrap">{r.kind === 'money' ? $t('app.promo_money', { amount: money($t, r.value, lang) }) : $t('app.promo_days', { days: r.value })}</b>
          </span>
        </div>
      </section>
    {/if}
    <div class="w-mainbar">
      <button class="w-btn w-tap" type="submit" disabled={!flow.ready}>{$t('app.promo_apply')}</button>
    </div>
  </form>
</main>

<style>
  .code {
    font-family: var(--mono);
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  .wrap {
    white-space: normal;
  }
</style>
