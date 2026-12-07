<script lang="ts">
  // Промокод: поле и «Применить», результат (деньги или дни) плиткой с галкой или ошибка с кодом
  // (model/promo.svelte.ts).
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import { useApp } from '../../../context'
  import { langOf } from '../../../model/fail'
  import { PromoFlow } from '../../../model/promo.svelte'
  import Icon from '../ui/Icon.svelte'
  import Page from '../ui/Page.svelte'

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

<Page title={$t('app.promo_title')}>
  <form class="form au-rise au-d1" onsubmit={apply}>
    <label class="au-sec small" for="promo">{$t('app.promo_label')}</label>
    <input id="promo" class="field code" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="64" bind:value={flow.code} />
    <button class="btn wide" type="submit" disabled={!flow.ready}>{$t('app.promo_apply')}</button>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  </form>
  {#if flow.result}
    <div class="au-group au-row done au-rise" role="status">
      <span class="au-ico ok"><Icon name="check" size={22} stroke={2} /></span>
      <span class="txt">
        <span class="t">
          {#if flow.result.kind === 'money'}{$t('app.promo_money', { amount: money($t, flow.result.value, lang) })}{:else}{$t('app.promo_days', { days: flow.result.value })}{/if}
        </span>
      </span>
    </div>
  {/if}
</Page>

<style>
  .form {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .form .au-sec {
    display: block;
    margin-bottom: 0;
  }
  .code {
    text-transform: uppercase;
    letter-spacing: 0.06em;
    font-variant-numeric: tabular-nums;
  }
  .done {
    margin-top: 16px;
  }
  .done .t {
    white-space: normal;
  }
</style>
