<script lang="ts">
  // Герой главной: блок цвета акцента во всю ширину, на полном экране заходит под вырез и кнопки Telegram
  // (текст ниже --safe-top). Иконка и название сервиса, крупно дни до конца и полоса срока на 30 дней вперёд.
  import { useT } from '../lib/context'
  import { date, plural } from '../lib/texts'
  import type { MeResponse } from '../lib/types.gen'
  import { isLive, TERM_DAYS, untilOf } from './model/home'
  import Logo from './ui/Logo.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()

  // Полоса срока: деление на день, ближайшие TERM_DAYS дней. Больше: полоса полная.
  const sub = $derived(me.sub)
  const live = $derived(isLive(sub))
  const days = $derived(sub?.days_left ?? 0)
  const until = $derived(sub ? $t('app.home_until', { date: date(untilOf(sub), me.lang) }) + (sub.tariff ? ` · ${sub.tariff}` : '') : '')
</script>

<header class="hero" class:quiet={!live}>
  <div class="brand">
    <Logo size={40} />
    <span class="name">{me.app_name}</span>
    {#if sub && live}<span class="status {sub.state}">{$t('app.home_status_' + sub.state)}</span>{/if}
  </div>

  {#if sub && live}
    <p class="days num"><b>{days}</b> <span>{plural(days, $t('app.days_forms').split('|'))}</span></p>
    <div class="term" aria-hidden="true">
      {#each { length: TERM_DAYS }, i (i)}<i class:on={i < days}></i>{/each}
    </div>
    <p class="until num">{until}</p>
  {:else if sub}
    <h1 class="headline">{$t('app.home_status_expired')}</h1>
    <p class="until num">{$t('app.home_ended', { date: date(sub.expires_at, me.lang) })}{sub.tariff ? ` · ${sub.tariff}` : ''}</p>
  {:else}
    <h1 class="headline">{$t('app.home_status_none')}</h1>
    <p class="lead">{$t('app.home_none_hint')}</p>
  {/if}
</header>

<style>
  .hero {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    padding: calc(max(16px, var(--safe-top)) + 6px) max(20px, var(--safe-right)) 50px max(20px, var(--safe-left));
    background: var(--accent);
    color: var(--accent-text);
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    align-self: stretch;
    min-height: 40px;
    margin-bottom: 28px;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 17px;
    font-weight: 700;
    letter-spacing: -0.01em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .status {
    position: relative;
    flex: none;
    padding: 4px 11px;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 650;
  }
  .status::before {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: inherit;
    box-shadow: inset 0 0 0 1.5px var(--accent-text);
    opacity: 0.5;
  }
  /* Пробный и ограниченный доступ заметнее: плашка цветом листа поверх акцента. */
  .status.grace,
  .status.trial {
    background: var(--surface);
    color: var(--text);
  }
  .status.grace::before,
  .status.trial::before {
    content: none;
  }
  .days {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }
  .days b {
    font-size: 112px;
    line-height: 0.9;
    font-weight: 800;
    letter-spacing: -0.055em;
  }
  .days span {
    font-size: 24px;
    font-weight: 600;
    opacity: 0.78;
  }
  .term {
    display: grid;
    grid-template-columns: repeat(30, 1fr);
    gap: 3px;
    align-self: stretch;
    height: 12px;
    margin-top: 22px;
  }
  .term i {
    border-radius: 2px;
    background: var(--accent-text);
    opacity: 0.24;
  }
  .term i.on {
    opacity: 1;
  }
  .until {
    margin-top: 10px;
    font-size: 15px;
    font-weight: 500;
  }
  .headline {
    font-size: 40px;
    line-height: 1.02;
    font-weight: 800;
    letter-spacing: -0.04em;
  }
  .lead {
    max-width: 32ch;
    text-wrap: pretty;
    margin-top: 10px;
    font-size: 16px;
  }
  .quiet {
    padding-bottom: 46px;
  }
</style>
