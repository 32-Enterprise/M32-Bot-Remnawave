<script lang="ts">
  // «Ещё»: разделы, которым не нашлось вкладки. Выключенные владельцем разделы не показываются (model/sections.ts).
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
  import { useApp } from './context'
  import { featureOn, MORE_ACCOUNT, MORE_MONEY, supportOn, visibleSections } from './model/sections'
  import Screen from './Screen.svelte'
  import LinkRow from './ui/LinkRow.svelte'
  import Rows from './ui/Rows.svelte'
  import Wallet from './ui/Wallet.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const { router } = app
</script>

<Screen title={$t('app.more_title')}>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {#if featureOn(m.features, 'balance')}
        <Wallet balance={m.balance} lang={m.lang} />
      {/if}
      <Rows title={$t('app.more_money')}>
        {#each visibleSections(MORE_MONEY, m.features) as s (s.to)}
          <LinkRow icon={s.icon} label={$t(s.key)} onclick={() => router.go(s.to)} />
        {/each}
      </Rows>
      <Rows title={$t('app.more_account')}>
        {#each visibleSections(MORE_ACCOUNT, m.features) as s (s.to)}
          <LinkRow icon={s.icon} label={$t(s.key)} onclick={() => router.go(s.to)} />
        {/each}
        {#if supportOn(m)}
          <LinkRow icon="support" label={$t('app.tile_support')} onclick={() => openChat(app.tg, app.win, m.bot_link)} />
        {/if}
      </Rows>
    {/snippet}
  </Async>
</Screen>
