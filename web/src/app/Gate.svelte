<script lang="ts">
  // Экраны Worker до кабинета: загрузка, вход, блокировка, «откройте заново из бота» и сбой запуска. Кабинет
  // открыт: children. Общие у встроенного вида и своего дизайна. Отказ, который повтором не исправить (раздел
  // выключен владельцем), показывается текстом сервера без «Повторить» (view.retry), как на экране входа.
  import type { Snippet } from 'svelte'
  import { useT } from '../lib/context'
  import Skeleton from '../lib/Skeleton.svelte'
  import { useApp } from './context'
  import Login from './Login.svelte'
  import Notice from './Notice.svelte'

  interface Props {
    children: Snippet
  }
  let { children }: Props = $props()
  const t = useT()
  const { session, ep } = useApp()
  const state = session.state
  const failure = session.failure
</script>

{#if $state === 'booting'}
  <Skeleton kind="home" />
{:else if $state === 'login'}
  <Login {ep} onDone={() => session.loggedIn()} />
{:else if $state === 'banned'}
  <Notice title={$t('err.banned')} />
{:else if $state === 'stale'}
  <Notice title={$t('app.reopen_title')} hint={$t('app.reopen_hint')} />
{:else if $state === 'failed' && $failure.status === 'error' && $failure.retry === false}
  <Notice title={$failure.text || $t('err.internal')} />
{:else if $state === 'failed'}
  <Notice title={$failure.status === 'offline' ? $t('app.offline') : $t('err.internal')} hint={$failure.status === 'offline' ? $t('app.offline_hint') : ''}>
    <button class="btn" type="button" onclick={() => session.boot()}>{$t('app.retry')}</button>
  </Notice>
{:else}
  {@render children()}
{/if}
