<script lang="ts">
  // Подписка: тариф, срок, лимиты, автопродление, ждущая смена тарифа с отменой, докупка трафика и устройства.
  // Действия в model/sub.svelte.ts.
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { date, devices, money, traffic } from '../lib/texts'
  import { useApp } from './context'
  import { untilOf } from './model/home'
  import { SubActions } from './model/sub.svelte'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const act = new SubActions({ ...app, t })
</script>

<Screen title={$t('app.sub_title')}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {@const s = m.sub}
      {#if !s}
        <div class="card stack">
          <p>{$t('app.home_none_hint')}</p>
          <button class="btn wide" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
        </div>
      {:else}
        <div class="card stack">
          <div class="head">
            <h2>{s.tariff || $t(s.imported ? 'app.sub_imported' : 'app.sub_trial')}</h2>
            <span class="pill {s.state}">{$t('app.home_status_' + s.state)}</span>
          </div>
          <dl class="facts">
            <div><dt>{$t('app.sub_until')}</dt><dd class="num">{date(untilOf(s), m.lang)}</dd></div>
            <div><dt>{$t('app.sub_traffic')}</dt><dd>{traffic($t, s.traffic_bytes)}</dd></div>
            <div><dt>{$t('app.sub_devices')}</dt><dd>{devices($t, s.devices)}</dd></div>
          </dl>
          <div class="two">
            <button class="btn soft" type="button" onclick={() => router.go('/connect')}>{$t('app.home_connect')}</button>
            <button class="btn" type="button" onclick={() => router.go('/buy')}>{$t('app.home_renew')}</button>
          </div>
          {#if !s.trial && !s.imported}
            <button class="btn line wide" type="button" disabled={act.busy} onclick={() => act.autorenew(!s.auto_renew)}>
              {$t(s.auto_renew ? 'app.sub_autorenew_off' : 'app.sub_autorenew_on')}
            </button>
          {/if}
        </div>

        {#if m.recurring.consent}
          {@const c = m.recurring.consent}
          {@const pr = c.can_confirm ? c.proposal : null}
          <div class="card stack">
            <h2>{$t('app.autopay_title')}</h2>
            <p>{$t('app.autopay_' + (c.status === 'active' ? 'on' : 'paused_' + c.why), { tariff: pr?.tariff ?? c.tariff, amount: money($t, pr?.amount ?? c.amount, m.lang), days: pr?.days ?? c.days })}</p>
            {#if pr}
              <button class="btn wide" type="button" disabled={act.busy} onclick={() => act.confirmAutopay(pr.tariff_id, pr.amount)}>{$t('app.autopay_confirm')}</button>
            {/if}
            <button class="btn line wide" type="button" disabled={act.busy} onclick={() => act.autopayOff()}>{$t('app.autopay_off')}</button>
          </div>
        {/if}

        {#if s.next}
          <div class="card stack next">
            <p>{$t(s.next.gift ? 'app.sub_next_gift' : 'app.sub_next', { date: date(s.next.starts_at, m.lang), tariff: s.next.tariff })}</p>
            {#if s.next.gift}
              <!-- подарок отменить нельзя -->
            {:else if act.asking === 'cancel'}
              <button class="btn danger wide" type="button" disabled={act.busy} onclick={() => act.cancelPlan()}>{$t('app.sub_cancel_confirm')}</button>
            {:else}
              <button class="btn line wide" type="button" onclick={() => (act.asking = 'cancel')}>{$t('app.sub_cancel')}</button>
            {/if}
          </div>
        {/if}

        {#if m.addons.traffic.length > 0 || m.addons.device_price > 0}
          <div class="card stack">
            <h2>{$t('app.sub_addons')}</h2>
            {#each m.addons.traffic as p (p.gb)}
              <button class="addon" type="button" disabled={act.busy} onclick={() => act.buyTraffic(p.gb)}>
                <span>{$t('app.sub_add_traffic', { gb: p.gb })}</span><b class="num">{money($t, p.price, m.lang)}</b>
              </button>
            {/each}
            {#if m.addons.device_price > 0}
              <button class="addon" type="button" disabled={act.busy} onclick={() => act.buyDevice()}>
                <span>{$t('app.sub_add_device')}</span><b class="num">{money($t, m.addons.device_price, m.lang)}</b>
              </button>
            {/if}
            <p class="hint">{$t('app.sub_addons_hint')}</p>
          </div>
        {/if}

        {#if act.failure}
          <div class="stack">
            <p class="error" role="alert">{act.failure}</p>
            {#if act.missing > 0}
              <button class="btn wide" type="button" onclick={() => router.go(`/topup/${act.missing}`)}>{$t('app.buy_topup_diff', { amount: money($t, act.missing, m.lang) })}</button>
            {/if}
          </div>
        {/if}

        <div class="card stack">
          {#if act.asking === 'revoke'}
            <button class="btn danger wide" type="button" disabled={act.busy} onclick={() => act.revokeLink()}>{$t('app.sub_revoke_confirm')}</button>
          {:else}
            <button class="btn line wide" type="button" onclick={() => (act.asking = 'revoke')}>{$t('app.sub_revoke')}</button>
          {/if}
          <p class="hint">{$t('app.sub_revoke_hint')}</p>
        </div>

        {#if !tg}
          <div class="stack">
            <button class="btn quiet wide" type="button" onclick={() => app.session.logout(false)}>{$t('app.logout')}</button>
            {#if act.asking === 'all'}
              <button class="btn danger wide" type="button" onclick={() => app.session.logout(true)}>{$t('app.logout_all_confirm')}</button>
            {:else}
              <button class="btn quiet wide" type="button" onclick={() => (act.asking = 'all')}>{$t('app.logout_all')}</button>
            {/if}
          </div>
        {/if}
      {/if}
    {/snippet}
  </Async>
</Screen>

<style>
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .pill {
    padding: 4px 10px;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 650;
    box-shadow: inset 0 0 0 1px currentColor;
    color: var(--ok);
  }
  .pill.trial,
  .pill.grace {
    color: var(--warn);
  }
  .pill.expired {
    box-shadow: inset 0 0 0 1px var(--line);
    color: var(--hint);
  }
  .facts {
    margin: 0;
  }
  .facts div {
    display: flex;
    justify-content: space-between;
    padding: 9px 0;
    border-bottom: 1px solid var(--line);
  }
  .facts dt {
    color: var(--hint);
  }
  .facts dd {
    margin: 0;
    font-weight: 600;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .next {
    border-color: var(--accent);
  }
  .addon {
    appearance: none;
    display: flex;
    justify-content: space-between;
    align-items: center;
    min-height: 52px;
    padding: 0 16px;
    border: 1.5px solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--text);
    font: 500 16px/1 var(--font);
    cursor: pointer;
  }
  .addon:disabled {
    opacity: 0.5;
  }
</style>
