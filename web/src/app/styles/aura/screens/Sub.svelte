<script lang="ts">
  // Подписка: тариф, состояние строкой, срок, трафик и устройства, «Подключить» и «Продлить», автопродление
  // переключателем, автоплатёж и ждущая смена, докупка, ссылка подписки и выход в браузере (model/sub.svelte.ts).
  // Без подписки «Купить» и тот же выход в браузере.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { devices, money, traffic } from '../../../../lib/texts'
  import { useApp } from '../../../context'
  import { untilOf } from '../../../model/home'
  import { SubActions } from '../../../model/sub.svelte'
  import Plans from '../sub/Plans.svelte'
  import Page from '../ui/Page.svelte'
  import { dayMonth, statusOf } from '../view'

  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const act = new SubActions({ ...app, t })
</script>

<Page title={$t('app.sub_title')}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {@const s = m.sub}
      {#if !s}
        <p class="au-note">{$t('app.home_none_hint')}</p>
        <button class="btn wide gap" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
      {:else}
        {@const st = statusOf(m)}
        <section class="hero au-rise au-d1" data-tone={st.tone}>
          <h2>{s.tariff || $t(s.imported ? 'app.sub_imported' : 'app.sub_trial')}</h2>
          <p class="state"><i></i>{$t(st.key)}</p>
          <dl class="facts">
            <div><dt>{$t('app.sub_until')}</dt><dd>{dayMonth(untilOf(s), m.lang)}</dd></div>
            <div><dt>{$t('app.sub_traffic')}</dt><dd>{traffic($t, s.traffic_bytes)}</dd></div>
            <div><dt>{$t('app.sub_devices')}</dt><dd>{devices($t, s.devices)}</dd></div>
          </dl>
          <div class="two">
            <button class="btn soft" type="button" onclick={() => router.go('/connect')}>{$t('app.home_connect')}</button>
            <button class="btn" type="button" onclick={() => router.go('/buy')}>{$t('app.home_renew')}</button>
          </div>
        </section>

        {#if !s.trial && !s.imported}
          <button class="au-group au-row gap8" type="button" role="switch" aria-checked={s.auto_renew} disabled={act.busy} onclick={() => act.autorenew(!s.auto_renew)}>
            <span class="txt"><span class="t">{$t('app.aura_autorenew')}</span><span class="s wrap">{$t('app.aura_autorenew_hint')}</span></span>
            <i class="au-switch" class:on={s.auto_renew} aria-hidden="true"></i>
          </button>
        {/if}

        <Plans {m} {s} {act} />

        {#if m.addons.traffic.length > 0 || m.addons.device_price > 0}
          <h2 class="au-sec small">{$t('app.sub_addons')}</h2>
          <ul class="au-group compact">
            {#each m.addons.traffic as p (p.gb)}
              <li>
                <button class="au-row" type="button" disabled={act.busy} onclick={() => act.buyTraffic(p.gb, p.price)}>
                  <span class="txt"><span class="t">{$t('app.sub_add_traffic', { gb: p.gb })}</span></span>
                  <span class="val link num">{money($t, p.price, m.lang)}</span>
                </button>
              </li>
            {/each}
            {#if m.addons.device_price > 0}
              <li>
                <button class="au-row" type="button" disabled={act.busy} onclick={() => act.buyDevice(m.addons.device_price)}>
                  <span class="txt"><span class="t">{$t('app.sub_add_device')}</span></span>
                  <span class="val link num">{money($t, m.addons.device_price, m.lang)}</span>
                </button>
              </li>
            {/if}
          </ul>
          <p class="au-note">{$t('app.sub_addons_hint')}</p>
        {/if}

        {#if act.failure}
          <p class="au-note error" role="alert">{act.failure}</p>
          {#if act.missing > 0}
            <button class="btn wide gap" type="button" onclick={() => router.go(`/topup/${act.missing}`)}>{$t('app.buy_topup_diff', { amount: money($t, act.missing, m.lang) })}</button>
          {/if}
        {/if}

        <h2 class="au-sec small">{$t('app.aura_sub_link')}</h2>
        <button class="au-group au-row compact" class:danger={act.asking === 'revoke'} type="button" disabled={act.busy} onclick={() => (act.asking === 'revoke' ? act.revokeLink() : (act.asking = 'revoke'))}>
          <span class="txt"><span class="t">{$t(act.asking === 'revoke' ? 'app.sub_revoke_confirm' : 'app.sub_revoke')}</span></span>
        </button>
        <p class="au-note">{$t('app.sub_revoke_hint')}</p>
      {/if}

      {#if !tg}
        <div class="out">
          <button class="btn wide quiet" type="button" onclick={() => app.session.logout(false)}>{$t('app.logout')}</button>
          {#if act.asking === 'all'}
            <button class="btn wide danger" type="button" onclick={() => app.session.logout(true)}>{$t('app.logout_all_confirm')}</button>
          {:else}
            <button class="btn wide quiet" type="button" onclick={() => (act.asking = 'all')}>{$t('app.logout_all')}</button>
          {/if}
        </div>
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  .gap {
    margin-top: 16px;
  }
  .gap8 {
    margin-top: 8px;
  }
  .hero {
    margin-top: 20px;
    padding: 18px 16px 16px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .hero h2 {
    overflow: hidden;
    font-size: 24px;
    line-height: 1.15;
    font-weight: 600;
    letter-spacing: -0.03em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  /* Состояние строкой с точкой цвета, без плашки. */
  .state {
    display: flex;
    align-items: center;
    gap: 7px;
    margin-top: 6px;
    color: var(--hint);
    font-size: 14px;
  }
  .state i {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--ok);
  }
  [data-tone='warn'] .state i {
    background: var(--warn);
  }
  [data-tone='danger'] .state i {
    background: var(--danger);
  }
  .facts {
    margin: 14px 0 0;
  }
  .facts div {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 10px 0;
    border-bottom: 1px solid var(--au-hair);
    font-size: 15px;
  }
  .facts dt {
    color: var(--hint);
  }
  .facts dd {
    margin: 0;
    font-weight: 500;
  }
  .facts dd::first-letter {
    text-transform: uppercase;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 14px;
  }
  .out {
    display: grid;
    gap: 4px;
    margin-top: 24px;
  }
</style>
