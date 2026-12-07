<script lang="ts">
  // Экран вида из отдельного куска сборки (load.ts): пока кусок идёт, скелет; нет связи, «Повторить».
  import Skeleton from '../../../lib/Skeleton.svelte'
  import { useT } from '../../../lib/context'
  import type { Screen } from '..'
  import { loadScreens, type ScreenName, type Screens } from './load'

  interface Props {
    name: ScreenName
    params: Record<string, string>
  }
  let { name, params }: Props = $props()
  const t = useT()
  let mod = $state<Screens | null>(null)
  let failed = $state(false)

  function load() {
    failed = false
    loadScreens().then(
      (m) => (mod = m),
      () => (failed = true),
    )
  }
  load()
</script>

{#if mod}
  {@const Current = mod[name] as unknown as Screen}
  <Current {params} />
{:else}
  <main class="wait">
    {#if failed}
      <div class="state" role="alert">
        <p class="title">{$t('app.offline')}</p>
        <p class="hint">{$t('app.offline_hint')}</p>
        <button class="btn" type="button" onclick={load}>{$t('app.retry')}</button>
      </div>
    {:else}
      <Skeleton />
    {/if}
  </main>
{/if}

<style>
  .wait {
    max-width: 480px;
    margin: 0 auto;
    padding: var(--top) var(--m) var(--low);
  }
  .state {
    display: grid;
    justify-items: center;
    gap: 10px;
    padding: 48px 8px;
    text-align: center;
  }
  .title {
    font: 600 17px/22px var(--font);
  }
</style>
