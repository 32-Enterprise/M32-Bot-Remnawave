<script lang="ts">
  // Автоплатёж с подтверждением и отключением, ждущая смена тарифа с отменой вторым нажатием (подарок не отменить).
  import { useT } from '../../../../lib/context'
  import { date, money } from '../../../../lib/texts'
  import type { MeResponse, SubView } from '../../../../lib/types.gen'
  import type { SubActions } from '../../../model/sub.svelte'

  interface Props {
    m: MeResponse
    s: SubView
    act: SubActions
  }
  let { m, s, act }: Props = $props()
  const t = useT()
</script>

{#if m.recurring.consent}
  {@const c = m.recurring.consent}
  {@const pr = c.can_confirm ? c.proposal : null}
  <h2 class="au-sec small">{$t('app.autopay_title')}</h2>
  <section class="box">
    <p>{$t('app.autopay_' + (c.status === 'active' ? 'on' : 'paused_' + c.why), { tariff: pr?.tariff ?? c.tariff, amount: money($t, pr?.amount ?? c.amount, m.lang), days: pr?.days ?? c.days })}</p>
    {#if pr}
      <button class="btn wide" type="button" disabled={act.busy} onclick={() => act.confirmAutopay(pr.tariff_id, pr.amount)}>{$t('app.autopay_confirm')}</button>
    {/if}
    <button class="btn wide quiet" type="button" disabled={act.busy} onclick={() => act.autopayOff()}>{$t('app.autopay_off')}</button>
  </section>
{/if}

{#if s.next}
  <section class="box next">
    <p>{$t(s.next.gift ? 'app.sub_next_gift' : 'app.sub_next', { date: date(s.next.starts_at, m.lang), tariff: s.next.tariff })}</p>
    {#if !s.next.gift}
      {#if act.asking === 'cancel'}
        <button class="btn wide danger" type="button" disabled={act.busy} onclick={() => act.cancelPlan()}>{$t('app.sub_cancel_confirm')}</button>
      {:else}
        <button class="btn wide quiet" type="button" onclick={() => (act.asking = 'cancel')}>{$t('app.sub_cancel')}</button>
      {/if}
    {/if}
  </section>
{/if}

<style>
  .box {
    display: grid;
    gap: 8px;
    padding: 16px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .box p {
    font-size: 15px;
    line-height: 1.45;
  }
  .next {
    margin-top: 8px;
    background: radial-gradient(90% 120% at 100% 0%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 60%), var(--surface);
  }
</style>
