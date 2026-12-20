<script lang="ts">
  // Подписка вида «Карта»: сама карта, срок, трафик и места реквизитами (название слева, значение справа),
  // автопродление переключателем, подключить и продлить, автоплатёж, ждущая смена тарифа, докупка, новая ссылка
  // и выход словами внизу. Без подписки «Купить», а в браузере под ним тоже выход. Опасное подтверждается шторкой.
  // Действия в model/sub.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { date, devices, money, traffic } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { homeKind, untilOf } from '../../model/home'
  import { SubActions } from '../../model/sub.svelte'
  import Ask from './Ask.svelte'
  import Block from './Block.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import SubCard from './SubCard.svelte'
  import SubMore from './SubMore.svelte'

  const t = useT()
  const app = useApp()
  const { router, tg } = app
  const me = app.me
  const act = new SubActions({ ...app, t })
</script>

<Page title={$t('app.sub_title')} back>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {@const s = m.sub}
      {#if !s}
        <p class="lead rise d1">{$t('app.home_none_hint')}</p>
        <button class="btn wide rise d2" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
        {#if !tg}
          <Block class="d3">
            <List>{@render out()}</List>
          </Block>
        {/if}
      {:else}
        <div class="solo rise d1"><SubCard sub={s} brand={m.app_name} lang={m.lang} ending={homeKind(m) === 'ending'} /></div>
        <Block class="d2">
          <List>
            <Row muted title={$t('app.sub_until')} value={date(untilOf(s), m.lang)} />
            <Row muted title={$t('app.sub_traffic')} value={traffic($t, s.traffic_bytes)} />
            <Row muted title={$t('app.sub_devices')} value={devices($t, s.devices)} />
            {#if !s.trial && !s.imported}
              <Row title={$t('app.card_autorenew')} sub={$t('app.card_autorenew_hint')} label="{$t('app.card_autorenew')}: {$t(s.auto_renew ? 'app.card_on' : 'app.card_off_state')}" disabled={act.busy} onclick={() => act.autorenew(!s.auto_renew)}>
                {#snippet right()}<span class="sw" class:on={s.auto_renew} aria-hidden="true"><i></i></span>{/snippet}
              </Row>
            {/if}
          </List>
        </Block>
        <div class="two rise d3">
          <button class="btn soft" type="button" onclick={() => router.go('/connect')}>{$t('app.home_connect')}</button>
          <button class="btn" type="button" onclick={() => router.go('/buy')}>{$t(s.trial ? 'app.home_buy' : 'app.home_renew')}</button>
        </div>

        <SubMore {m} {act} />

        {#if act.failure && !act.asking}
          <p class="error" role="alert">{act.failure}</p>
          {#if act.missing > 0}
            <button class="btn wide" type="button" onclick={() => router.go(`/topup/${act.missing}`)}>{$t('app.buy_topup_diff', { amount: money($t, act.missing, m.lang) })}</button>
          {/if}
        {/if}

        <Block class="d5">
          <List>
            <Row tone="danger" title={$t('app.sub_revoke')} sub={$t('app.card_revoke_hint')} onclick={() => (act.asking = 'revoke')} />
            {#if !tg}{@render out()}{/if}
          </List>
        </Block>

        {#if act.asking === 'revoke'}
          <Ask title={$t('app.sub_revoke_confirm')} hint={$t('app.sub_revoke_hint')} ok={$t('app.sub_revoke')} busy={act.busy} failure={act.failure} onok={() => act.revokeLink()} onclose={() => (act.asking = '')} />
        {:else if act.asking === 'cancel' && s.next}
          <Ask title={$t('app.sub_cancel_confirm')} ok={$t('app.sub_cancel')} busy={act.busy} failure={act.failure} onok={() => act.cancelPlan()} onclose={() => (act.asking = '')} />
        {/if}
      {/if}
      {#if act.asking === 'all'}
        <Ask title={$t('app.logout_all_confirm')} ok={$t('app.logout_all')} onok={() => app.session.logout(true)} onclose={() => (act.asking = '')} />
      {/if}
    {/snippet}
  </Async>
</Page>

{#snippet out()}
  <Row title={$t('app.logout')} onclick={() => app.session.logout(false)} />
  <Row tone="danger" title={$t('app.logout_all')} onclick={() => (act.asking = 'all')} />
{/snippet}

<style>
  .lead {
    margin: 8px 0 24px;
    color: var(--hint);
    font: 400 17px/22px var(--font);
  }
  .solo {
    margin-top: 20px;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 16px;
  }
  .sw {
    position: relative;
    flex: none;
    width: 51px;
    height: 31px;
    border-radius: 16px;
    background: var(--surface-2);
    box-shadow: inset 0 0 0 1px var(--hair);
    transition: background 0.2s;
  }
  .sw i {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 27px;
    height: 27px;
    border-radius: 50%;
    background: #fff;
    box-shadow:
      0 2px 6px rgb(0 0 0 / 0.18),
      0 0 0 0.5px rgb(0 0 0 / 0.06);
    transition: transform 0.25s var(--spring);
  }
  .sw.on {
    background: var(--ok);
  }
  .sw.on i {
    transform: translateX(20px);
  }
  .error {
    margin: 16px 0 8px;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
