<script lang="ts">
  // Получение подарка: вставить ссылку или код из сообщения друга (model/claim.svelte.ts).
  import { useT } from '../lib/context'
  import { useApp } from './context'
  import { ClaimFlow } from './model/claim.svelte'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const flow = new ClaimFlow({ ...app, t })

  function claim(ev: Event) {
    ev.preventDefault()
    void flow.claim()
  }
</script>

<Screen title={$t('app.gift_claim_title')}>
  <form class="card stack" onsubmit={claim}>
    <label class="stack">
      <span class="hint">{$t('app.gift_claim_label')}</span>
      <input class="field code" autocomplete="off" autocapitalize="none" spellcheck="false" maxlength="200" bind:value={flow.code} />
    </label>
    <button class="btn wide" type="submit" disabled={!flow.ready}>{$t('app.gift_claim_apply')}</button>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    {#if flow.result}
      {@const result = flow.result}
      <p class="ok" role="status">
        {$t(result.queued ? 'app.gift_claimed_queued' : 'app.gift_claimed', { tariff: result.tariff, days: result.days })}
      </p>
      <button class="btn wide soft" type="button" onclick={() => router.go(result.queued ? '/sub' : '/connect')}>{$t(result.queued ? 'app.tile_sub' : 'app.home_connect')}</button>
    {/if}
  </form>
</Screen>

<style>
  .code {
    font-family: var(--mono);
    letter-spacing: 0.02em;
  }
  .ok {
    color: var(--ok);
    font-weight: 650;
  }
</style>
