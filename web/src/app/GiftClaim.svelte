<script lang="ts">
  // Получение подарка: вставить ссылку или код из сообщения друга.
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import type { GiftClaimResponse } from '../lib/types.gen'
  import { useApp } from './context'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { ep, router } = app
  const me = app.me

  let code = $state('')
  let busy = $state(false)
  let failure = $state('')
  let result = $state<GiftClaimResponse | null>(null)

  async function claim(ev: Event) {
    ev.preventDefault()
    if (busy || code.trim() === '') return
    busy = true
    failure = ''
    try {
      result = await ep.giftClaim(code.trim())
      code = ''
      await me.refresh()
    } catch (e) {
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    } finally {
      busy = false
    }
  }
</script>

<Screen title={$t('app.gift_claim_title')}>
  <form class="card stack" onsubmit={claim}>
    <label class="stack">
      <span class="hint">{$t('app.gift_claim_label')}</span>
      <input class="field code" autocomplete="off" autocapitalize="none" spellcheck="false" maxlength="200" bind:value={code} />
    </label>
    <button class="btn wide" type="submit" disabled={busy || code.trim() === ''}>{$t('app.gift_claim_apply')}</button>
    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
    {#if result}
      <p class="ok" role="status">
        {$t(result.queued ? 'app.gift_claimed_queued' : 'app.gift_claimed', { tariff: result.tariff, days: result.days })}
      </p>
      <button class="btn wide soft" type="button" onclick={() => router.go(result?.queued ? '/sub' : '/connect')}>{$t(result.queued ? 'app.tile_sub' : 'app.home_connect')}</button>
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
