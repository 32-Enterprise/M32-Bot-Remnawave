<script lang="ts">
  // Каркас кабинета: вход, блокировка, техработы и экраны по маршруту. Кусок вида не загрузился (нет связи):
  // сообщение и «Повторить», которое открывает страницу заново. Свой дизайн владельца рисует оболочка моста
  // (app/design), а если он не ответил, кабинет показывает встроенный вид.
  import { tick } from 'svelte'
  import { useT } from '../lib/context'
  import { useApp } from './context'
  import Gate from './Gate.svelte'
  import Notice from './Notice.svelte'
  import Routes from './Routes.svelte'
  import type { DesignMount, Style } from './styles'

  interface Props {
    /** Вид кабинета; null: его кусок сборки не загрузился. */
    view: Style | null
    /** Свой дизайн: оболочка моста и источник; null: встроенный вид. */
    design?: DesignMount | null
  }
  let { view, design = null }: Props = $props()
  const t = useT()
  const { session, win } = useApp()
  const revision = session.revision
  let fellBack = $state(false)

  // Кнопки Telegram роутер берёт после того, как оболочка ушла: она снимает свои при уходе.
  async function fallback() {
    fellBack = true
    await tick()
    design?.onFallback()
  }
</script>

{#if !view}
  <Notice title={$t('app.offline')} hint={$t('app.offline_hint')}>
    <button class="btn" type="button" onclick={() => win.location.reload()}>{$t('app.retry')}</button>
  </Notice>
{:else if design && !fellBack}
  <design.Shell {view} page={design.page} texts={design.texts} onFallback={fallback} />
{:else}
  <Gate>
    {#key $revision}
      <Routes {view} />
    {/key}
  </Gate>
{/if}
