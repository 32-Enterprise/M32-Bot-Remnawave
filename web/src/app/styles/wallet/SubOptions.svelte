<script lang="ts">
  // Настройки подписки группами: автопродление переключателем (у купленной), автоплатёж с подтверждением
  // новой суммы и отключением, ждущая смена тарифа с отменой через шторку (подарок отменить нельзя).
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import type { SubActions } from '../../model/sub.svelte'
  import Ask from './Ask.svelte'
  import I from './I.svelte'

  interface Props {
    act: SubActions
    me: MeResponse
  }
  let { act, me }: Props = $props()
  const t = useT()
  const s = $derived(me.sub)
</script>

{#if s && !s.trial && !s.imported}
  <section class="w-group w-gap">
    <button class="w-row big w-tap" type="button" role="switch" aria-checked={s.auto_renew} disabled={act.busy} onclick={() => act.autorenew(!s.auto_renew)}>
      <span class="w-sq" style:--c="var(--w-sq-green)"><I name="renew" /></span>
      <span class="w-t"><b>{$t('app.wallet_autorenew')}</b><small class="wrap">{$t('app.wallet_autorenew_hint')}</small></span>
      <span class="w-switch" class:on={s.auto_renew} aria-hidden="true"></span>
    </button>
  </section>
{/if}

{#if me.recurring.consent}
  {@const c = me.recurring.consent}
  {@const pr = c.can_confirm ? c.proposal : null}
  <section class="w-group w-gap">
    <div class="w-row big">
      <span class="w-sq" style:--c="var(--w-sq-brand)"><I name="card" /></span>
      <span class="w-t">
        <b>{$t('app.autopay_title')}</b>
        <small class="wrap">
          {$t('app.autopay_' + (c.status === 'active' ? 'on' : 'paused_' + c.why), { tariff: pr?.tariff ?? c.tariff, amount: money($t, pr?.amount ?? c.amount, me.lang), days: pr?.days ?? c.days })}
        </small>
      </span>
    </div>
    {#if pr}
      <button class="w-row link w-tap" type="button" disabled={act.busy} onclick={() => act.confirmAutopay(pr.tariff_id, pr.amount)}>{$t('app.autopay_confirm')}</button>
    {/if}
    <button class="w-row danger w-tap" type="button" disabled={act.busy} onclick={() => act.autopayOff()}>{$t('app.autopay_off')}</button>
  </section>
{/if}

{#if s?.next}
  {@const n = s.next}
  <section class="w-group w-gap">
    <div class="w-row big">
      <span class="w-sq" style:--c={n.gift ? 'var(--w-sq-pink)' : 'var(--w-sq-orange)'}><I name={n.gift ? 'gift' : 'clock'} /></span>
      <span class="w-t"><small class="wrap text">{$t(n.gift ? 'app.sub_next_gift' : 'app.sub_next', { date: date(n.starts_at, me.lang), tariff: n.tariff })}</small></span>
    </div>
    {#if !n.gift}
      <button class="w-row danger w-tap" type="button" onclick={() => (act.asking = 'cancel')}>{$t('app.sub_cancel')}</button>
    {/if}
  </section>
  {#if act.asking === 'cancel'}
    <Ask
      id="sub-cancel"
      icon="clock"
      color="var(--w-sq-orange)"
      title={$t('app.wallet_cancel_q')}
      say={$t('app.wallet_cancel_say')}
      yes={$t('app.sub_cancel')}
      danger
      busy={act.busy}
      failure={act.failure}
      onyes={() => act.cancelPlan()}
      onclose={() => (act.asking = '')}
    />
  {/if}
{/if}

{#if act.failure && !act.asking}<p class="w-error" role="alert">{act.failure}</p>{/if}

<style>
  .wrap {
    text-wrap: pretty;
  }
  .text {
    color: var(--text);
    font-size: 17px;
    line-height: 22px;
  }
</style>
