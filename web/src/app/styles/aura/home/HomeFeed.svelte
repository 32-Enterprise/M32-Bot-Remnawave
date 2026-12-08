<script lang="ts">
  // Низ главной: одна строка-предложение «Пригласить друзей» и последние операции по балансу со ссылкой «Все».
  // Операции догружаются отдельно и появляются, только если они есть. Выключенного раздела нет.
  import { useT } from '../../../../lib/context'
  import type { MeResponse } from '../../../../lib/types.gen'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { featureOn } from '../../../model/sections'
  import Icon from '../ui/Icon.svelte'
  import OpRow from '../ui/OpRow.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()

  const ref = $derived(featureOn(me.features, 'referrals'))
  const history = createLoader(() => (featureOn(me.features, 'balance') ? ep.history() : Promise.resolve({ items: [] })))
  const items = $derived($history.status === 'ready' ? $history.data.items.slice(0, 3) : [])
</script>

{#if ref}
  <button class="au-group au-row offer au-press" type="button" onclick={() => router.go('/ref')}>
    <span class="au-ico acc"><Icon name="users" /></span>
    <span class="txt"><span class="t">{$t('app.tile_ref')}</span><span class="s">{$t('app.aura_ref_hint')}</span></span>
    <span class="au-chev"><Icon name="chev" size={18} stroke={2} /></span>
  </button>
{/if}

{#if items.length > 0}
  <h2 class="au-sec">{$t('app.aura_ops')}<button type="button" onclick={() => router.go('/history')}>{$t('app.aura_all')}</button></h2>
  <ul class="au-group">
    {#each items as it, i (i)}
      <OpRow item={it} lang={me.lang} />
    {/each}
  </ul>
{/if}

<style>
  .offer {
    margin-top: 8px;
  }
</style>
