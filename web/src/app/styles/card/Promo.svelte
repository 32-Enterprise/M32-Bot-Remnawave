<script lang="ts">
  // Промокод вида «Карта»: крупное поле кода, «Применить» снизу, итог строкой с галкой (model/promo.svelte.ts).
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { PromoFlow } from '../../model/promo.svelte'
  import Bar from './Bar.svelte'
  import Icon from './Icon.svelte'
  import Page from './Page.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')
  const flow = new PromoFlow({ ...app, t })
  const formId = $props.id()

  function apply(ev: Event) {
    ev.preventDefault()
    void flow.apply()
  }
</script>

<Page title={$t('app.promo_title')} back flow>
  {#snippet lead()}{$t('app.card_promo_lead')}{/snippet}
  <form id={formId} class="form rise d2" onsubmit={apply}>
    <input class="field code" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="64" aria-label={$t('app.promo_label')} placeholder={$t('app.promo_label')} bind:value={flow.code} />
  </form>
  {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  {#if flow.result}
    {@const r = flow.result}
    <p class="done rise" role="status">
      <span class="ok"><Icon name="check" size={20} /></span>
      {r.kind === 'money' ? $t('app.promo_money', { amount: money($t, r.value, lang) }) : $t('app.promo_days', { days: r.value })}
    </p>
  {/if}
</Page>

<Bar>
  <button class="btn wide" type="submit" form={formId} disabled={!flow.ready}>{$t('app.promo_apply')}</button>
</Bar>

<style>
  .form {
    margin-top: 24px;
  }
  .code {
    width: 100%;
    min-height: 60px;
    padding: 0 18px;
    border-radius: 18px;
    background: var(--surface);
    font: 600 20px/1 var(--font);
    letter-spacing: 0.08em;
    text-align: center;
    text-transform: uppercase;
  }
  .code::placeholder {
    color: var(--hint);
    font-weight: 500;
    letter-spacing: 0;
    text-transform: none;
  }
  .error {
    margin: 12px 0 0;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
  /* Итог строкой под полем: галка и слова, без коробки. */
  .done {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    margin: 16px 2px 0;
    font: 500 16px/22px var(--font);
  }
  .ok {
    flex: none;
    display: grid;
    place-items: center;
    height: 22px;
    color: var(--ok);
    --i-w: 2.2;
  }
</style>
