<script lang="ts">
  // Низ главной: строка про друзей без карточки и последние операции выпиской со ссылкой на всю историю.
  // Операции догружаются отдельно и появляются, только если они есть. Выключенного раздела нет.
  import { untrack } from 'svelte'
  import { useT } from '../../../../lib/context'
  import type { MeResponse } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { historyLoader, refLoader, refTile } from '../../../model/data'
  import { featureOn } from '../../../model/sections'
  import OpRow from '../ui/OpRow.svelte'
  import { dayMonth } from '../view'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app

  const ref = $derived(featureOn(me.features, 'referrals'))
  const history = historyLoader(app, untrack(() => featureOn(me.features, 'balance')))
  // Подпись строки про друзей по режиму бонуса: деньги на баланс или дни подписки.
  const friends = refLoader(app, untrack(() => featureOn(me.features, 'referrals')))
  const items = $derived($history.status === 'ready' ? $history.data.items.slice(0, 3) : [])
</script>

{#if ref}
  <button class="invite au-press" type="button" onclick={() => router.go('/ref')}>
    <span class="t">{$t('app.tile_ref')}</span>
    <span class="s">{refTile($friends.status === 'ready' ? $friends.data : null, $t, 'app.aura_ref_hint', 'app.aura_ref_hint_days')}</span>
  </button>
{/if}

{#if items.length > 0}
  <h2 class="au-sec">{$t('app.aura_ops')}<button type="button" onclick={() => router.go('/history')}>{$t('app.aura_all')}</button></h2>
  <ul class="ops">
    {#each items as it, i (i)}
      <OpRow item={it} lang={me.lang} note={dayMonth(it.created_at, me.lang)} />
    {/each}
  </ul>
{/if}

<style>
  .invite {
    appearance: none;
    display: block;
    width: 100%;
    margin-top: 20px;
    padding: 12px 4px;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .invite .t {
    display: block;
    color: var(--link);
    font-size: 16px;
    font-weight: 550;
  }
  .invite .s {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font-size: 14px;
  }
  .ops {
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
