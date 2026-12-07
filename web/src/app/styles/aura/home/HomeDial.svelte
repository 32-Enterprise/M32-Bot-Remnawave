<script lang="ts">
  // Циферблат главной по подписке: сколько дней осталось из ближайших 30 и до какого числа; кончилась: ноль и дата
  // конца; нет подписки: пробный период или цена «от» самого дешёвого срока. Цифры только из данных абонента.
  import { useT } from '../../../../lib/context'
  import { money, plural } from '../../../../lib/texts'
  import type { MeResponse, TariffView } from '../../../../lib/types.gen'
  import { untilOf } from '../../../model/home'
  import { cheapest } from '../../../model/buy.svelte'
  import Dial from '../ui/Dial.svelte'
  import { dayMonth, dialShare, moneyParts } from '../view'

  interface Props {
    me: MeResponse
    /** Тарифы для цены «от»; null, пока не пришли. */
    tariffs: TariffView[] | null
    /** Подпись состояния для чтеца экрана. */
    status: string
  }
  let { me, tariffs, status }: Props = $props()
  const t = useT()

  const sub = $derived(me.sub)
  const days = $derived(sub && sub.state !== 'expired' ? sub.days_left : 0)
  const word = $derived(plural(days, $t('app.days_forms').split('|')))
  const from = $derived(tariffs && tariffs.length > 0 ? Math.min(...tariffs.map(cheapest)) : null)
  const paid = $derived(me.paid_trial && !me.paid_trial.free_too ? me.paid_trial : null)
</script>

{#if sub}
  {@const until = sub.state === 'expired' ? $t('app.home_ended', { date: dayMonth(sub.expires_at, me.lang) }) : $t('app.home_until', { date: dayMonth(untilOf(sub), me.lang) })}
  <Dial frac={dialShare(me)} flow={sub.state !== 'expired' && sub.traffic_bytes <= 0} label="{status}, {days} {word}, {until}">
    <span class="cap">{$t('app.aura_left')}</span>
    <p class="big num"><b>{days}</b><span>{word}</span></p>
    <span class="sub" class:off={sub.state === 'expired'}>{until}</span>
  </Dial>
{:else if me.trial_available && paid}
  {@const pw = plural(paid.days, $t('app.days_forms').split('|'))}
  <Dial frac={Math.min(paid.days / 30, 1)} ghost label="{status}, {$t('app.aura_trial_cap')}">
    <span class="cap">{$t('app.aura_trial_cap')}</span>
    <p class="big num"><b>{paid.days}</b><span>{pw}</span></p>
    <span class="sub accent">{$t('app.aura_for_price', { price: money($t, paid.price, me.lang) })}</span>
  </Dial>
{:else if me.trial_available}
  <Dial frac={0} ghost label="{status}, {$t('app.aura_trial_cap')}">
    <span class="cap">{$t('app.aura_trial_cap')}</span>
    <p class="word">{$t('app.aura_free')}</p>
  </Dial>
{:else}
  <Dial frac={0} ghost label={status}>
    <span class="cap">{$t('app.aura_from_cap')}</span>
    {#if from !== null}
      {@const p = moneyParts($t, from, me.lang)}
      <p class="big num price"><b>{p.value}</b><span>{p.unit}</span></p>
    {:else}
      <span class="au-sk blank"></span>
    {/if}
  </Dial>
{/if}

<style>
  .cap {
    font-size: 13px;
    font-weight: 450;
    color: var(--hint);
    letter-spacing: 0.01em;
  }
  .big {
    display: flex;
    align-items: baseline;
    gap: 6px;
    margin-top: 2px;
  }
  .big b {
    font-size: 72px;
    line-height: 0.95;
    font-weight: 560;
    letter-spacing: -0.05em;
    font-variant-numeric: tabular-nums;
  }
  .big span {
    font-size: 20px;
    font-weight: 450;
    color: var(--hint);
    letter-spacing: -0.01em;
  }
  /* Цена длиннее дней: цифра мельче, чтобы не упиралась в дугу. */
  .price b {
    font-size: 52px;
  }
  .sub {
    margin-top: 8px;
    font-size: 15px;
    font-weight: 500;
  }
  .accent {
    color: var(--link);
  }
  .off {
    color: var(--danger);
  }
  .word {
    margin-top: 6px;
    font-size: 30px;
    line-height: 1.1;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .blank {
    width: 104px;
    height: 52px;
    margin-top: 10px;
    border-radius: 14px;
  }
</style>
