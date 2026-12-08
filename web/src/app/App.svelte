<script lang="ts">
  // Каркас кабинета: вход, блокировка, техработы и экраны по маршруту. Кусок вида не загрузился (нет связи):
  // сообщение и «Повторить», которое открывает страницу заново.
  import { useT } from '../lib/context'
  import { useApp } from './context'
  import Login from './Login.svelte'
  import Notice from './Notice.svelte'
  import Routes from './Routes.svelte'
  import type { Style } from './styles'
  import Skeleton from '../lib/Skeleton.svelte'

  interface Props {
    /** Вид кабинета; null: его кусок сборки не загрузился. */
    view: Style | null
  }
  let { view }: Props = $props()
  const t = useT()
  const { session, ep, win } = useApp()
  const state = session.state
  const failure = session.failure
  const revision = session.revision
</script>

{#if !view}
  <Notice title={$t('app.offline')} hint={$t('app.offline_hint')}>
    <button class="btn" type="button" onclick={() => win.location.reload()}>{$t('app.retry')}</button>
  </Notice>
{:else if $state === 'booting'}
  <Skeleton kind="home" />
{:else if $state === 'login'}
  <Login {ep} onDone={() => session.loggedIn()} />
{:else if $state === 'banned'}
  <Notice title={$t('err.banned')} />
{:else if $state === 'stale'}
  <Notice title={$t('app.reopen_title')} hint={$t('app.reopen_hint')} />
{:else if $state === 'failed'}
  <Notice title={$failure.status === 'offline' ? $t('app.offline') : $t('err.internal')} hint={$failure.status === 'offline' ? $t('app.offline_hint') : ''}>
    <button class="btn" type="button" onclick={() => session.boot()}>{$t('app.retry')}</button>
  </Notice>
{:else}
  {#key $revision}
    <Routes {view} />
  {/key}
{/if}
