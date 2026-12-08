<script lang="ts">
  // Операции на главной: три последних движения по балансу и «Все» к истории. Пока нет ни одного, блока нет.
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import Ops from './Ops.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const history = historyLoader(app)
</script>

{#if $history.status === 'ready' && $history.data.items.length > 0}
  <div class="w-sec"><h2>{$t('app.wallet_ops')}</h2><button type="button" onclick={() => router.go('/history')}>{$t('app.wallet_all')}</button></div>
  <Ops items={$history.data.items.slice(0, 3)} {lang} />
{/if}
