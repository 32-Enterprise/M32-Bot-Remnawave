<script lang="ts">
  // Плитки разного веса под действиями: устройства высокой плиткой со стопкой мест тарифа (занятые с именем
  // устройства, свободные пустой рамкой), трафик и продление. Устройства догружаются отдельно; выключенного раздела
  // нет, тогда две плитки рядом.
  import { useT } from '../../../../lib/context'
  import { money, traffic } from '../../../../lib/texts'
  import type { MeResponse, SubView, TariffView } from '../../../../lib/types.gen'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { deviceTitle } from '../../../model/devices.svelte'
  import { untilOf } from '../../../model/home'
  import { renewNote, renewOffer } from '../../../model/renew'
  import { featureOn } from '../../../model/sections'
  import Icon from '../ui/Icon.svelte'
  import type { AuraIcon } from '../ui/icons'
  import { dayMonth, renewTile } from '../view'

  interface Props {
    me: MeResponse
    sub: SubView
    tariffs: TariffView[] | null
  }
  let { me, sub, tariffs }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()

  const showDevices = $derived(featureOn(me.features, 'devices'))
  const list = createLoader(() => (featureOn(me.features, 'devices') ? ep.devices() : Promise.resolve({ devices: [] })))
  const devs = $derived($list.status === 'ready' ? $list.data.devices : null)
  // Мест тарифа немного: рисуются все, занятые сверху. Без лимита или много мест: только занятые, до четырёх.
  const slots = $derived(sub.devices > 0 && sub.devices <= 6 ? sub.devices : Math.min(devs?.length ?? 0, 4))
  const until = $derived(dayMonth(untilOf(sub), me.lang))
  const offer = $derived(renewOffer(sub, tariffs ?? []))
  const price = $derived(offer.period ? money($t, offer.period.price, me.lang) : '')
  const kind = $derived(renewTile(me))
  const consent = $derived(me.recurring.consent)

  const icon = (platform: string): AuraIcon => {
    const p = platform.toLowerCase()
    if (/ios|iphone|ipad/.test(p)) return 'phone'
    if (/android/.test(p)) return 'android'
    if (/tv/.test(p)) return 'tv'
    if (/mac/.test(p)) return 'laptop'
    return 'desktop'
  }
</script>

<section class="bento" class:pair={!showDevices} aria-label={$t('app.tile_sub')}>
  {#if showDevices}
    <button class="au-tile tall au-press au-rise au-d6" type="button" onclick={() => router.go('/devices')}>
      <span class="lbl">{$t('app.sub_devices')}<Icon name="chev" size={20} /></span>
      {#if devs}
        <span class="count num"><b>{devs.length}</b>{#if sub.devices > 0}<span>{$t('app.aura_of', { max: sub.devices })}</span>{/if}</span>
        <span class="slots" aria-hidden="true">
          {#each { length: slots }, i (i)}
            {@const d = devs[i]}
            {#if d}
              <i class="slot"><Icon name={icon(d.platform)} size={14} stroke={2} />{deviceTitle(d)}</i>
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

  <button class="au-tile au-press au-rise au-d6" type="button" onclick={() => router.go('/sub')}>
    <span class="lbl">{$t('app.sub_traffic')}</span>
    {#if sub.traffic_bytes <= 0}
      <svg class="inf" viewBox="0 0 36 18" aria-hidden="true">
        <path class="base" d="M18 9c-3-3.9-5.2-5.6-8.2-5.6a5.6 5.6 0 0 0 0 11.2c3 0 5.2-1.7 8.2-5.6s5.2-5.6 8.2-5.6a5.6 5.6 0 0 1 0 11.2c-3 0-5.2-1.7-8.2-5.6z" pathLength="100" />
        <path class="run" d="M18 9c-3-3.9-5.2-5.6-8.2-5.6a5.6 5.6 0 0 0 0 11.2c3 0 5.2-1.7 8.2-5.6s5.2-5.6 8.2-5.6a5.6 5.6 0 0 1 0 11.2c-3 0-5.2-1.7-8.2-5.6z" pathLength="100" />
      </svg>
    {/if}
    <span class="val">{traffic($t, sub.traffic_bytes)}</span>
    <span class="mini">{sub.traffic_bytes <= 0 ? $t('app.aura_all_devices') : $t('app.aura_by_tariff', { tariff: sub.tariff })}</span>
  </button>

  {#if kind === 'autopay' && consent}
    <button class="au-tile au-press au-rise au-d7" type="button" onclick={() => router.go('/sub')}>
      <span class="lbl">{$t('app.autopay_title')}</span>
      <i class="switch on" aria-hidden="true"></i>
      <span class="val">{until}</span>
      <span class="mini num">{$t('app.aura_will_charge', { amount: money($t, consent.amount, me.lang) })}</span>
    </button>
  {:else if kind === 'autorenew'}
    <button class="au-tile au-press au-rise au-d7" type="button" onclick={() => router.go('/sub')}>
      <span class="lbl">{$t('app.aura_autorenew')}</span>
      <i class="switch on" aria-hidden="true"></i>
      <span class="val">{until}</span>
      {#if price}<span class="mini num">{$t('app.aura_from_balance', { amount: price })}</span>{/if}
    </button>
  {:else}
    <button class="au-tile au-press au-rise au-d7" type="button" onclick={() => router.go(offer.to)}>
      <span class="lbl">{$t(kind === 'buy' ? 'app.home_buy' : 'app.home_renew')}<Icon name="chev" size={20} /></span>
      {#if offer.period}
        <span class="val num">{offer.from ? $t('app.home_price_from', { price }) : price}</span>
      {:else}
        <span class="au-sk val-sk"></span>
      {/if}
      <span class="mini">{renewNote(offer, sub, $t)}</span>
    </button>
  {/if}
</section>

<style>
  .bento {
    display: grid;
    grid-template-columns: 1.12fr 1fr;
    grid-template-rows: auto auto;
    gap: 8px;
    margin-top: 24px;
  }
  .pair {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: auto;
  }
  .tall {
    grid-row: span 2;
    display: flex;
    flex-direction: column;
  }
  .lbl :global(.au-i) {
    margin-right: -4px;
  }
  .count {
    display: flex;
    align-items: baseline;
    gap: 6px;
    margin-top: 4px;
  }
  .count b {
    font-size: 32px;
    line-height: 1;
    font-weight: 560;
    letter-spacing: -0.045em;
  }
  .count span {
    font-size: 16px;
    color: var(--hint);
  }
  .val-sk {
    width: 72px;
    height: 18px;
    margin: 7px 0 3px;
  }
  .count-sk {
    width: 64px;
    height: 30px;
    margin-top: 6px;
    border-radius: 10px;
  }
  /* Стопка мест тарифа: высота плитки занята делом. */
  .slots {
    display: grid;
    gap: 3px;
    margin-top: auto;
    padding-top: 10px;
  }
  .slot {
    height: 20px;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 8px;
    border-radius: 6px;
    background: var(--surface-2);
    color: var(--text);
    font-size: 12px;
    font-weight: 500;
    font-style: normal;
    white-space: nowrap;
    overflow: hidden;
  }
  .free {
    background: transparent;
    border: 1px dashed color-mix(in srgb, var(--hint) 40%, transparent);
  }
  /* Бесконечность для трафика без лимита: по петле бежит свет. */
  .inf {
    position: absolute;
    right: 14px;
    top: 14px;
    width: 36px;
    height: 18px;
    fill: none;
    stroke-linecap: round;
  }
  .base {
    stroke: color-mix(in srgb, var(--text) 14%, transparent);
    stroke-width: 2.2;
  }
  .run {
    stroke: var(--link);
    stroke-width: 2.2;
    stroke-dasharray: 14 86;
    animation: run 2.6s linear infinite;
  }
  @keyframes run {
    to {
      stroke-dashoffset: -100;
    }
  }
  .switch {
    position: absolute;
    right: 14px;
    top: 12px;
    width: 38px;
    height: 22px;
    border-radius: 11px;
    background: color-mix(in srgb, var(--text) 16%, transparent);
  }
  .switch::after {
    content: '';
    position: absolute;
    left: 2px;
    top: 2px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: white;
    box-shadow: 0 1px 3px color-mix(in srgb, black 30%, transparent);
  }
  .switch.on {
    background: var(--au-fill);
  }
  .switch.on::after {
    left: 18px;
  }
</style>
