<script lang="ts">
  // «Ещё»: разделы, которым не нашлось вкладки. Выключенные владельцем разделы не показываются.
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
  import { useApp } from './context'
  import Screen from './Screen.svelte'
  import type { IconName } from './ui/icons'
  import LinkRow from './ui/LinkRow.svelte'
  import Rows from './ui/Rows.svelte'
  import Wallet from './ui/Wallet.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const { router } = app

  type Item = [to: string, key: string, icon: IconName, feature: string]
  const payments: Item[] = [
    ['/sub', 'app.tile_sub', 'sub', ''],
    ['/history', 'app.tile_history', 'history', 'balance'],
    ['/promo', 'app.tile_promo', 'promo', 'promo'],
    ['/gift', 'app.tile_gift', 'gift', 'gifts'],
  ]
  const account: Item[] = [
    ['/ref', 'app.tile_ref', 'ref', 'referrals'],
    ['/link', 'app.tile_link', 'link', ''],
  ]
  const on = (features: string[], f: string) => f === '' || features.includes(f)
</script>

<Screen title={$t('app.more_title')}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {#if on(m.features, 'balance')}
        <Wallet balance={m.balance} lang={m.lang} />
      {/if}
      <Rows title={$t('app.more_money')}>
        {#each payments.filter(([, , , f]) => on(m.features, f)) as [to, key, icon] (to)}
          <LinkRow {icon} label={$t(key)} onclick={() => router.go(to)} />
        {/each}
      </Rows>
      <Rows title={$t('app.more_account')}>
        {#each account.filter(([, , , f]) => on(m.features, f)) as [to, key, icon] (to)}
          <LinkRow {icon} label={$t(key)} onclick={() => router.go(to)} />
        {/each}
        {#if m.bot_link && on(m.features, 'support')}
          <LinkRow icon="support" label={$t('app.tile_support')} onclick={() => openChat(app.tg, app.win, m.bot_link)} />
        {/if}
      </Rows>
    {/snippet}
  </Async>
</Screen>
