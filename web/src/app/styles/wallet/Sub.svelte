<script lang="ts">
  // Подписка «Кошелька»: тариф и состояние, срок, трафик и места строками, «Подключить» и «Продлить»;
  // автопродление переключателем, автоплатёж, ждущая смена тарифа с отменой, докупка и ссылка подписки с новой
  // ссылкой через шторку. Без подписки: что сделать. Действия в model/sub.svelte.ts.
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { isLive, untilOf } from '../../model/home'
  import { SubActions } from '../../model/sub.svelte'
  import Empty from './Empty.svelte'
  import { dayMonth } from './format'
  import Head from './Head.svelte'
  import I from './I.svelte'
  import SubAddons from './SubAddons.svelte'
  import SubLink from './SubLink.svelte'
  import SubOptions from './SubOptions.svelte'
  import SubPlan from './SubPlan.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const act = new SubActions({ ...app, t })
  const sub = $derived($me.status === 'ready' ? $me.data.sub : null)
  const hint = $derived(sub && $me.status === 'ready' ? $t('app.wallet_sub_state', { state: $t('app.home_status_' + sub.state), date: dayMonth(untilOf(sub), $me.data.lang) }) : '')
</script>

<main class="w-screen w-page">
  <Head title={$t('app.sub_title')} {hint} />
  {#if $me.status === 'ready'}
    {@const m = $me.data}
    {#if !m.sub}
      <Empty icon="shield" color="var(--w-sq-brand)" title={$t('app.home_status_none')} text={$t('app.home_none_hint')}>
        <button class="w-btn w-tap" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
      </Empty>
    {:else}
      {@const s = m.sub}
      <SubPlan sub={s} lang={m.lang} />
      <div class="pair w-rise d2">
        <button class="w-btn soft w-tap" type="button" onclick={() => router.go('/connect')}><I name="plug" />{$t('app.home_connect')}</button>
        <button class="w-btn w-tap" type="button" onclick={() => router.go('/buy')}><I name="renew" />{$t('app.home_renew')}</button>
      </div>
      <SubOptions {act} me={m} />
      <SubAddons {act} me={m} />
      {#if isLive(s)}<SubLink {act} />{/if}
    {/if}
  {/if}
</main>

<style>
  .pair {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 12px;
  }
</style>
