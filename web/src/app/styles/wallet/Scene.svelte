<script lang="ts">
  // Сцена главной: цвет бренда во всю ширину, на полном экране заходит под вырез и кнопки Telegram. Знак и имя,
  // подпись, крупное число дней в медальоне, пилюля с датой и зарядом срока. Пока доступ есть, четыре круглых
  // действия; без доступа одна большая кнопка и тихая ссылка. Что показать, решает scene.ts по модели главной.
  import { useT } from '../../../lib/context'
  import { haptic, openChat } from '../../../lib/telegram'
  import { money, plural } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { HomeAction } from '../../model/home'
  import { supportLink, supportOn } from '../../model/sections'
  import { FreeTrial } from '../../model/trial.svelte'
  import Logo from '../../ui/Logo.svelte'
  import { count } from './count'
  import { dayMonth } from './format'
  import I from './I.svelte'
  import { ctaOf, liveActs, sceneOf } from './scene'
  import Seal from './Seal.svelte'

  interface Props {
    me: MeResponse
    /** Куда ведёт «Продлить»: свой тариф, пока тарифы не пришли все тарифы. */
    renewTo: string
  }
  let { me, renewTo }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const trial = new FreeTrial({ ...app, t })

  const sc = $derived(sceneOf(me))
  const live = $derived(sc.kind === 'active' || sc.kind === 'ending')
  const acts = $derived(liveActs(me, renewTo))
  const cta = $derived(ctaOf(me))
  const unit = $derived(sc.days === null ? '' : plural(sc.days, $t('app.days_forms').split('|')))

  function go(to: string) {
    haptic(tg, 'light')
    router.go(to)
  }
  function act(a: HomeAction) {
    if (a.kind === 'trial') void trial.start()
    else go(a.to)
  }
  const label = (a: HomeAction) => (a.price === undefined ? $t(a.key) : $t(a.key, { price: money($t, a.price, me.lang) }))
</script>

<header class="hero" class:ending={sc.kind === 'ending'}>
  <div class="bar w-rise">
    <span class="brand"><Logo size={32} /><span class="name">{me.app_name}</span></span>
    {#if supportOn(me)}
      <button class="w-round w-tap" type="button" aria-label={$t('app.tile_support')} onclick={() => openChat(tg, app.win, supportLink(me))}>
        <I name="chat" />
      </button>
    {/if}
  </div>

  <p class="label w-rise d1">{$t(sc.label)}</p>
  <p class="figure w-rise d1">
    <Seal />
    {#if sc.days !== null}
      <span class="w-sr">{sc.days} {unit}</span>
      <b class="days" aria-hidden="true" use:count={sc.days}></b><span class="unit" aria-hidden="true">{unit}</span>
    {:else}
      <b class="word">{$t(sc.headline)}</b>
    {/if}
  </p>
  {#if sc.chip}
    <span class="chip w-rise d2" class:plain={sc.chip.pie === null}>
      {#if sc.chip.pie !== null}<i class="pie" style:--p={sc.chip.pie} aria-hidden="true"></i>{/if}
      {$t(sc.chip.key, { date: sc.chip.date ? dayMonth(sc.chip.date, me.lang) : '' })}
    </span>
  {/if}

  {#if live}
    <nav class="acts w-rise d3" style:--n={acts.length}>
      {#each acts as a (a.key)}
        <button class="act w-tap" class:main={a.main} type="button" onclick={() => go(a.to)}>
          <span class="disc"><I name={a.icon} /></span>{$t(a.key)}
        </button>
      {/each}
    </nav>
  {:else}
    <div class="cta w-rise d3">
      <button class="w-btn on-hero w-tap" type="button" disabled={cta.main.kind === 'trial' && trial.busy} onclick={() => act(cta.main)}>{label(cta.main)}</button>
      {#if cta.second}
        {@const second = cta.second}
        <button class="cta-link w-tap" type="button" onclick={() => act(second)}>{label(second)}</button>
      {/if}
      {#if trial.failure}<p class="fail" role="alert">{trial.failure}</p>{/if}
      {#if trial.channel}
        <button class="cta-link w-tap" type="button" onclick={() => openChat(tg, app.win, trial.channel)}>{$t('app.trial_channel')}</button>
      {/if}
    </div>
  {/if}
</header>

<style>
  .hero {
    position: relative;
    isolation: isolate;
    overflow: hidden;
    padding: max(16px, var(--safe-top)) max(16px, var(--safe-right)) 48px max(16px, var(--safe-left));
    background: var(--w-hero);
    color: var(--w-on-hero);
    text-align: center;
  }
  /* Свет сцены: мягкий источник сверху, к низу тон глубже. Один оттенок. */
  .hero::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -2;
    background:
      radial-gradient(110% 62% at 50% -6%, var(--w-hero-hi), transparent 74%),
      linear-gradient(transparent 40%, var(--w-hero-lo));
  }
  .bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    height: 44px;
    text-align: left;
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .name {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .label {
    margin-top: 20px;
    font-size: 15px;
    line-height: 20px;
    font-weight: 500;
    color: color-mix(in srgb, var(--w-on-hero) 80%, transparent);
  }
  .figure {
    position: relative;
    display: flex;
    align-items: baseline;
    justify-content: center;
    gap: 8px;
    min-height: 76px;
    margin-top: 6px;
    line-height: 1;
  }
  /* Пропорциональные цифры: моноширинные разносят «113» в «1 1 3». */
  .days {
    font-size: 76px;
    font-weight: 700;
    letter-spacing: -0.04em;
    font-variant-numeric: proportional-nums lining-nums;
  }
  .unit {
    font-size: 34px;
    font-weight: 600;
    letter-spacing: -0.02em;
    color: color-mix(in srgb, var(--w-on-hero) 72%, transparent);
  }
  .word {
    align-self: center;
    max-width: 300px;
    font-size: 40px;
    line-height: 44px;
    font-weight: 700;
    letter-spacing: -0.03em;
    text-wrap: balance;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    margin-top: 18px;
    padding: 0 14px 0 9px;
    border-radius: 16px;
    font-size: 15px;
    font-weight: 500;
    background: color-mix(in srgb, var(--w-on-hero) 14%, transparent);
  }
  .chip.plain {
    padding: 0 14px;
  }
  /* Скоро кончится: пилюля ярче, подпись над числом говорит то же словами. */
  .ending .chip {
    background: var(--w-on-hero);
    color: var(--w-hero);
  }
  /* Заряд срока: закрашенная доля это сколько осталось из ближайших 30 дней. */
  .pie {
    --p: 0;
    width: 16px;
    height: 16px;
    flex: none;
    padding: 3px;
    border-radius: 50%;
    background: conic-gradient(currentColor calc(var(--p) * 360deg), transparent 0) content-box;
    box-shadow: inset 0 0 0 1.5px currentColor;
    opacity: 0.85;
  }
  .acts {
    --n: 4;
    display: grid;
    grid-template-columns: repeat(var(--n), 1fr);
    gap: 8px;
    margin: 26px 4px 0;
  }
  .act {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    line-height: 16px;
    font-weight: 500;
    text-align: center;
  }
  .disc {
    width: 52px;
    height: 52px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: color-mix(in srgb, var(--w-on-hero) 15%, transparent);
    box-shadow: inset 0 1px 0 color-mix(in srgb, var(--w-on-hero) 18%, transparent);
  }
  .main .disc {
    background: var(--w-on-hero);
    color: var(--w-hero);
    box-shadow: none;
  }
  .cta {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
    margin-top: 28px;
  }
  .cta-link {
    display: inline-flex;
    align-items: center;
    height: 44px;
    margin-top: -8px;
    padding: 0 16px;
    font-size: 15px;
    line-height: 20px;
    font-weight: 500;
    color: color-mix(in srgb, var(--w-on-hero) 80%, transparent);
  }
  .fail {
    font-size: 15px;
    line-height: 20px;
  }
</style>
