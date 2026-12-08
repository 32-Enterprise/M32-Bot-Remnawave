<script lang="ts">
  // Свой экран вида по адресу. Экраны лежат отдельным куском сборки: уже загружены, рисуются сразу; нет,
  // пока грузятся, на месте скелет, не загрузились, ошибка с повтором.
  import { useT } from '../../../lib/context'
  import Skeleton from '../../../lib/Skeleton.svelte'
  import { useApp } from '../../context'
  import { loadedScreens, loadScreens, pick, type Screens } from './load'

  const t = useT()
  const path = useApp().router.path
  let screens = $state<Screens | null>(loadedScreens())
  let failed = $state(false)

  function load() {
    failed = false
    loadScreens().then(
      (s) => (screens = s),
      () => (failed = true),
    )
  }
  if (!loadedScreens()) load()
  const found = $derived(screens ? pick(screens, $path) : null)
</script>

{#if found}
  {#key found.screen}
    <found.screen params={found.params} />
  {/key}
{:else}
  <main class="w-screen w-page">
    {#if failed}
      <p class="w-error" role="alert">{$t('app.offline')}</p>
      <button class="w-btn soft w-tap" type="button" onclick={load}>{$t('app.retry')}</button>
    {:else}
      <Skeleton />
    {/if}
  </main>
{/if}
