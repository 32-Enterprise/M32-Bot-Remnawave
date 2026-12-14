<script lang="ts">
  // Плитки под действиями, каждая своего веса. Устройства высокой плиткой: крупно сколько из скольких и стопка мест
  // тарифа (занятые с именем, свободные пустой рамкой). Трафик знаком бесконечности или объёмом. Продление
  // фразой: когда и сколько спишем, а без автоплатежа залитая плитка с ценой. Устройства грузит главная;
  // выключенного раздела нет, тогда две плитки рядом.
  import { useT } from '../../../../lib/context'
  import { money, traffic } from '../../../../lib/texts'
  import type { DevicesResponse, MeResponse, SubView, TariffView } from '../../../../lib/types.gen'
  import type { Loader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { deviceTitle } from '../../../model/devices.svelte'
  import { untilOf } from '../../../model/home'
  import { renewOffer } from '../../../model/renew'
  import { featureOn } from '../../../model/sections'
  import Icon from '../ui/Icon.svelte'
  import { deviceIcon } from '../devices/platform'
  import { countParts, dayMonth, renewTile, termText } from '../view'

  interface Props {
    me: MeResponse
    sub: SubView
    tariffs: TariffView[] | null
    /** Устройства абонента: грузит главная, их видит и плашка предупреждения. */
    list: Loader<DevicesResponse>
  }
  let { me, sub, tariffs, list }: Props = $props()
  const t = useT()
  const { router } = useApp()

  const showDevices = $derived(featureOn(me.features, 'devices'))
  const devs = $derived($list.status === 'ready' ? $list.data.devices : null)
  // Мест тарифа немного: рисуются все, занятые сверху. Без лимита или много мест: только занятые, до четырёх.
  const slots = $derived(sub.devices > 0 && sub.devices <= 6 ? sub.devices : Math.min(devs?.length ?? 0, 4))
  const until = $derived(dayMonth(untilOf(sub), me.lang))
  const offer = $derived(renewOffer(sub, tariffs ?? []))
  const price = $derived(offer.period ? money($t, offer.period.price, me.lang) : '')
  const kind = $derived(renewTile(me))
  const consent = $derived(me.recurring.consent)
  const unlim = $derived(sub.traffic_bytes <= 0)
</script>

<section class="bento" class:pair={!showDevices} aria-label={$t('app.tile_sub')}>
  {#if showDevices}
    <button class="au-tile tall au-press au-rise au-d6" type="button" aria-label={$t('app.sub_devices')} onclick={() => router.go('/devices')}>
      {#if devs}
        {@const c = sub.devices > 0 ? { value: String(devs.length), unit: $t('app.aura_of_devices', { max: sub.devices }) } : countParts($t, 'app.aura_devices_count', devs.length)}
        <span class="count num">
          {#if c.value}<b>{c.value}</b>{/if}
          <span>{c.unit}</span>
        </span>
        <span class="slots" aria-hidden="true">
          {#each { length: slots }, i (i)}
            {@const d = devs[i]}
            {#if d}
              <i class="slot"><Icon name={deviceIcon(d.platform)} size={14} stroke={2} />{deviceTitle(d)}</i>
            {:else}
              <i class="slot free"></i>
            {/if}
          {/each}
        </span>
      {:else}
        <span class="au-sk count-sk"></span>
      {/if}
    </button>
  {/if}

  <button class="au-tile traffic au-press au-rise au-d6" type="button" onclick={() => router.go('/sub')}>
    {#if unlim}
      <svg class="inf" viewBox="0 0 36 18" aria-hidden="true">
        <path class="base" d="M18 9c-3-3.9-5.2-5.6-8.2-5.6a5.6 5.6 0 0 0 0 11.2c3 0 5.2-1.7 8.2-5.6s5.2-5.6 8.2-5.6a5.6 5.6 0 0 1 0 11.2c-3 0-5.2-1.7-8.2-5.6z" pathLength="100" />
        <path class="run" d="M18 9c-3-3.9-5.2-5.6-8.2-5.6a5.6 5.6 0 0 0 0 11.2c3 0 5.2-1.7 8.2-5.6s5.2-5.6 8.2-5.6a5.6 5.6 0 0 1 0 11.2c-3 0-5.2-1.7-8.2-5.6z" pathLength="100" />
      </svg>
      <span class="say">{$t('app.aura_traffic_unlim')}</span>
    {:else}
      <span class="gb num">{traffic($t, sub.traffic_bytes)}</span>
      <span class="say quiet">{$t('app.aura_traffic_cap')}</span>
    {/if}
  </button>

  {#if (kind === 'autopay' && consent) || kind === 'autorenew'}
    {@const sum = kind === 'autopay' && consent ? money($t, consent.amount, me.lang) : price}
    <button class="au-tile auto au-press au-rise au-d7" type="button" onclick={() => router.go('/sub')}>
      <span class="head">{$t(kind === 'autopay' ? 'app.autopay_title' : 'app.aura_autorenew')}<i class="au-switch on" aria-hidden="true"></i></span>
      {#if sum}
        <span class="when">{$t(kind === 'autopay' ? 'app.aura_autopay_next' : 'app.aura_autorenew_next', { date: until, amount: sum })}</span>
      {:else}
        <span class="when">{until}</span>
      {/if}
    </button>
  {:else}
    <button class="au-tile renew au-press au-rise au-d7" type="button" onclick={() => router.go(offer.to)}>
      <span class="act">{$t(kind === 'buy' ? 'app.home_buy' : 'app.home_renew')}</span>
      {#if offer.period}
        <span class="price num">{offer.from ? $t('app.home_price_from', { price }) : price}</span>
        {#if !offer.from}<span class="term">{$t('app.aura_for_term', { term: termText($t, offer.period.days) })}</span>{/if}
      {:else}
        <span class="au-sk val-sk"></span>
      {/if}
    </button>
  {/if}
</section>

<style>
  .bento {
    display: grid;
    grid-template-columns: 1.12fr 1fr;
    grid-template-rows: auto 1fr;
    gap: 8px;
    margin-top: 28px;
  }
  .pair {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: auto;
  }
  .tall {
    grid-row: span 2;
    display: flex;
    flex-direction: column;
    padding: 16px 14px 14px;
  }
  /* Сколько из скольких: цифра крупно, подпись рядом, никакой подписи сверху. */
  .count {
    display: flex;
    align-items: baseline;
    gap: 6px;
    padding: 0 2px;
  }
  .count b {
    font-size: 40px;
    line-height: 0.9;
    font-weight: 560;
    letter-spacing: -0.05em;
  }
  .count span {
    font-size: 15px;
    line-height: 1.2;
    color: var(--hint);
  }
  .count-sk {
    width: 96px;
    height: 34px;
    border-radius: 10px;
  }
  .val-sk {
    width: 72px;
    height: 22px;
    margin-top: 6px;
  }
  /* Стопка мест тарифа: высота плитки занята делом. */
  .slots {
    display: grid;
    gap: 4px;
    margin-top: auto;
    padding-top: 14px;
  }
  .slot {
    height: 24px;
    display: flex;
    align-items: center;
    gap: 7px;
    padding: 0 8px;
    border-radius: 7px;
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 500;
    font-style: normal;
    white-space: nowrap;
    overflow: hidden;
  }
  .slot :global(.au-i) {
    flex: none;
    color: var(--hint);
  }
  .free {
    background: transparent;
    border: 1px dashed color-mix(in srgb, var(--hint) 34%, transparent);
  }
  /* Трафик: сам знак и есть значение, по петле бежит свет. */
  .traffic {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 16px;
  }
  .inf {
    width: 52px;
    height: 26px;
    fill: none;
    stroke-linecap: round;
  }
  .base {
    stroke: color-mix(in srgb, var(--text) 14%, transparent);
    stroke-width: 2.4;
  }
  .run {
    stroke: var(--link);
    stroke-width: 2.4;
    stroke-dasharray: 14 86;
    animation: run 2.6s linear infinite;
  }
  @keyframes run {
    to {
      stroke-dashoffset: -100;
    }
  }
  .say {
    font-size: 15px;
    font-weight: 550;
    line-height: 1.25;
    letter-spacing: -0.01em;
    text-wrap: balance;
  }
  .gb {
    font-size: 26px;
    line-height: 1;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .quiet {
    margin-top: -6px;
    color: var(--hint);
    font-weight: 450;
  }
  /* Автоплатёж: переключатель в строке с названием, ниже одной фразой когда и сколько. */
  .auto {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 14px 14px 16px 16px;
  }
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    font-size: 15px;
    font-weight: 550;
  }
  .head .au-switch {
    transform: scale(0.86);
    transform-origin: right center;
  }
  .when {
    font-size: 14px;
    line-height: 1.35;
    color: var(--hint);
    text-wrap: pretty;
  }
  /* Продление без автоплатежа: действие, поэтому плитка залита тоном бренда. */
  .renew {
    display: flex;
    flex-direction: column;
    padding: 14px 16px 16px;
    background: var(--au-tint);
    box-shadow: none;
  }
  button.renew:active {
    background: var(--au-tint-2);
  }
  .act {
    font-size: 15px;
    font-weight: 600;
    color: var(--link-on-tone);
  }
  .price {
    margin-top: 10px;
    font-size: 24px;
    line-height: 1;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .term {
    margin-top: 4px;
    font-size: 13px;
    color: var(--hint-on-tone);
  }
</style>
