<script lang="ts">
  // История баланса «Кошелька»: все движения группой строк (значок по причине, дата, приход зелёным).
  // Пусто: что здесь появится и кнопка пополнения.
  import { untrack } from 'svelte'
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import { langOf } from '../../model/fail'
  import { featureOn } from '../../model/sections'
  import Empty from './Empty.svelte'
  import Head from './Head.svelte'
  import Ops from './Ops.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const on = $derived($me.status === 'ready' && featureOn($me.data.features, 'balance'))
  const list = historyLoader(app, untrack(() => on))
</script>

<main class="w-screen w-page">
  <Head title={$t('app.history_title')} />
  <Async view={$list} retry={() => list.reload()}>
    {#snippet loading()}<i class="w-sk wait" aria-hidden="true"></i>{/snippet}
    {#snippet children(d)}
      {#if d.items.length === 0}
        <Empty icon="history" title={$t('app.history_empty')}>
          {#if on}<button class="w-btn soft w-tap" type="button" onclick={() => router.go('/topup')}>{$t('app.home_topup')}</button>{/if}
        </Empty>
      {:else}
        <div class="w-rise d1"><Ops items={d.items} lang={langOf($me)} /></div>
      {/if}
    {/snippet}
  </Async>
</main>

<style>
  .wait {
    height: 280px;
    border-radius: 20px;
  }
</style>
