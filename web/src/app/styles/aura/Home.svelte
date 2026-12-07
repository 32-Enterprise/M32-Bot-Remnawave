<script lang="ts">
  // Главная вида «Свет»: сцена со светом цвета состояния, циферблат срока, пилюля состояния и действия кругами;
  // ниже плитки подписки, а без живой подписки шаги и тарифы; внизу друзья и операции. Что главное и что
  // показать, решает model/home.ts, вид только рисует.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { isLive } from '../../model/home'
  import { FreeTrial } from '../../model/trial.svelte'
  import HomeActs from './home/HomeActs.svelte'
  import HomeBar from './home/HomeBar.svelte'
  import HomeDial from './home/HomeDial.svelte'
  import HomeFeed from './home/HomeFeed.svelte'
  import HomeSkeleton from './home/HomeSkeleton.svelte'
  import HomeStart from './home/HomeStart.svelte'
  import HomeTiles from './home/HomeTiles.svelte'
  import Icon from './ui/Icon.svelte'
  import Light from './ui/Light.svelte'
  import { statusOf } from './view'

  const t = useT()
  const app = useApp()
  const me = app.me
  const trial = new FreeTrial({ ...app, t })
  const list = createLoader(() => app.ep.tariffs())
  const tariffs = $derived($list.status === 'ready' ? $list.data.tariffs : null)
</script>

<Async view={$me} retry={() => me.reload()}>
  {#snippet loading()}<HomeSkeleton />{/snippet}
  {#snippet children(m)}
    {@const st = statusOf(m)}
    {@const live = isLive(m.sub)}
    <main class="home au-home" data-tone={st.tone}>
      <section class="scene">
        <Light kind="scene" dim={!live} />
        <HomeBar me={m} />
        <HomeDial me={m} {tariffs} status={$t(st.key)} />
        <div class="status au-rise au-d3">
          {#if m.sub}
            <button class="chip au-press" type="button" onclick={() => app.router.go('/sub')}>
              <i class="dot"></i>{$t(st.key)}<i class="sep"></i><span class="plan">{m.sub.tariff}</span><Icon name="chev" size={16} />
            </button>
          {:else}
            <span class="chip"><i class="dot"></i>{$t(st.key)}</span>
          {/if}
        </div>
        <HomeActs me={m} {tariffs} {trial} />
      </section>

      {#if live && m.sub}
        <HomeTiles me={m} sub={m.sub} {tariffs} />
      {:else}
        <HomeStart {tariffs} lang={m.lang} steps={!m.sub} trial={m.trial_available && (!m.paid_trial || m.paid_trial.free_too)} />
      {/if}
      <HomeFeed me={m} />
    </main>
  {/snippet}
</Async>

<style>
  .home {
    position: relative;
    isolation: isolate;
    max-width: 480px;
    margin: 0 auto;
    padding: var(--au-top) 16px calc(var(--safe-bottom) + 112px);
  }
  /* Тон состояния красит свет сцены, дугу и пилюлю. */
  .home[data-tone='warn'] {
    --au-state: var(--warn);
  }
  .home[data-tone='danger'] {
    --au-state: var(--danger);
  }
  .scene {
    position: relative;
    isolation: isolate;
  }
  .status {
    display: flex;
    justify-content: center;
    margin-top: 16px;
  }
  .chip {
    appearance: none;
    height: 32px;
    max-width: 100%;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 0 12px 0 10px;
    border: 0;
    border-radius: 16px;
    background: color-mix(in srgb, var(--au-state) 14%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--au-state) 22%, transparent);
    color: var(--text);
    font: 500 14px/1 var(--font);
  }
  /* Кнопка ниже 44 px на вид, но касание выше и ниже пилюли тоже её. */
  button.chip {
    position: relative;
  }
  button.chip::after {
    content: '';
    position: absolute;
    inset: -6px 0;
  }
  .dot {
    width: 8px;
    height: 8px;
    flex: none;
    border-radius: 50%;
    background: var(--ok);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--ok) 24%, transparent);
  }
  [data-tone='warn'] .dot {
    background: var(--warn);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--warn) 24%, transparent);
  }
  [data-tone='danger'] .dot {
    background: var(--danger);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--danger) 24%, transparent);
  }
  [data-tone='idle'] .chip {
    background: var(--au-veil-1);
    box-shadow: inset 0 0 0 1px var(--au-hair);
  }
  [data-tone='idle'] .dot {
    background: var(--hint);
    box-shadow: none;
  }
  .sep {
    width: 1px;
    height: 14px;
    flex: none;
    background: color-mix(in srgb, var(--text) 20%, transparent);
  }
  .plan {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .chip :global(.au-i) {
    flex: none;
    margin-left: -4px;
    color: var(--hint);
  }
</style>
