<script lang="ts">
  // Получение подарка вида «Карта»: крупное поле для ссылки или кода, «Получить» снизу, итог строкой и куда дальше
  // (model/claim.svelte.ts).
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { ClaimFlow } from '../../model/claim.svelte'
  import Bar from './Bar.svelte'
  import Icon from './Icon.svelte'
  import Page from './Page.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const flow = new ClaimFlow({ ...app, t })
  const formId = $props.id()

  function claim(ev: Event) {
    ev.preventDefault()
    void flow.claim()
  }
</script>

<Page title={$t('app.gift_claim_title')} back flow>
  <form id={formId} class="form rise d2" onsubmit={claim}>
    <textarea class="field code" rows="3" autocomplete="off" autocapitalize="none" spellcheck="false" maxlength="200" aria-label={$t('app.gift_claim_label')} placeholder={$t('app.gift_claim_label')} bind:value={flow.code}></textarea>
  </form>
  {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  {#if flow.result}
    {@const r = flow.result}
    <p class="done rise" role="status">
      <span class="ok"><Icon name="check" size={20} /></span>
      {$t(r.queued ? 'app.gift_claimed_queued' : 'app.gift_claimed', { tariff: r.tariff, days: r.days })}
    </p>
  {/if}
</Page>

<Bar>
  {#if flow.result}
    {@const r = flow.result}
    <button class="btn wide" type="button" onclick={() => router.go(r.queued ? '/sub' : '/connect')}>{$t(r.queued ? 'app.tile_sub' : 'app.home_connect')}</button>
  {:else}
    <button class="btn wide" type="submit" form={formId} disabled={!flow.ready}>{$t('app.gift_claim_apply')}</button>
  {/if}
</Bar>

<style>
  .form {
    margin-top: 24px;
  }
  .code {
    width: 100%;
    min-height: 96px;
    padding: 14px 16px;
    border-radius: 18px;
    background: var(--surface);
    font: 500 16px/22px var(--font);
    resize: none;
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
  }
</style>
