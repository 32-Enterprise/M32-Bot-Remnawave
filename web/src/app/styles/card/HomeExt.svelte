<script lang="ts">
  // Услуги абонента на своём сайте владельца, например конфиги в кабинете: бот их только показывает, кнопка
  // ведёт на сайт. Услуг нет: блока нет.
  import { useT } from '../../../lib/context'
  import { openExternal } from '../../../lib/telegram'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import Block from './Block.svelte'
  import { dayMonth } from './format'
  import List from './List.svelte'
  import Row from './Row.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const { tg, win } = useApp()
  const url = $derived(me.ext_url ?? '')
</script>

{#if me.ext?.length}
  <Block title={$t('app.ext_title')} link={url ? { text: $t('app.ext_open'), go: () => openExternal(tg, win, url) } : undefined} class="d5">
    <List>
      {#each me.ext as it, i (i)}
        <Row icon="grid" title={it.title} sub={$t('app.ext_until', { date: dayMonth(it.expires_at, me.lang) })} />
      {/each}
    </List>
  </Block>
{/if}
