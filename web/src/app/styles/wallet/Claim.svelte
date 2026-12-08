<script lang="ts">
  // Получение подарка в «Кошельке»: ссылка или код из сообщения друга крупно в группе, «Получить» внизу.
  // Получен: строка с зелёной отметкой (что включится и когда) и «Подключить». Ошибка с кодом и подсвеченное поле.
  // Логика в model/claim.svelte.ts.
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { useApp } from '../../context'
  import { ClaimFlow } from '../../model/claim.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const flow = new ClaimFlow({ ...app, t })

  async function claim(ev: Event) {
    ev.preventDefault()
    await flow.claim()
    if (flow.result) haptic(app.tg, 'success')
  }
</script>

<main class="w-screen w-page">
  <Head title={$t('app.gift_claim_title')} hint={$t('app.wallet_claim_hint')} />
  <form onsubmit={claim}>
    <label class="w-group w-input w-rise d1" class:bad={!!flow.failure}>
      <span class="cap">{$t('app.gift_claim_label')}</span>
      <input autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="300" bind:value={flow.code} aria-invalid={!!flow.failure} />
    </label>
    {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
    {#if flow.result}
      {@const r = flow.result}
      <section class="w-group w-gap w-rise" role="status">
        <div class="w-row big">
          <span class="w-sq lg" style:--c="var(--w-sq-green)"><I name="check" /></span>
          <span class="w-t"><b class="wrap">{$t(r.queued ? 'app.gift_claimed_queued' : 'app.gift_claimed', { tariff: r.tariff, days: r.days })}</b></span>
        </div>
      </section>
    {/if}
    <div class="w-mainbar">
      {#if flow.result}
        <button class="w-btn w-tap" type="button" onclick={() => router.go('/connect')}><I name="plug" />{$t('app.home_connect')}</button>
      {:else}
        <button class="w-btn w-tap" type="submit" disabled={!flow.ready}>{$t('app.gift_claim_apply')}</button>
      {/if}
    </div>
  </form>
</main>

<style>
  .wrap {
    white-space: normal;
  }
  .w-input input {
    font-size: 20px;
  }
</style>
