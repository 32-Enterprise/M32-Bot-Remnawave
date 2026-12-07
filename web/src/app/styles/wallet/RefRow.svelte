<script lang="ts">
  // Строка «Пригласить друзей» на главной: сколько пришло и сколько получено, пока никого нет, за что бонус.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { refLoader } from '../../model/data'
  import I from './I.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const ref = refLoader(app)
  const stats = $derived($ref.status === 'ready' && $ref.data.invited > 0 ? $ref.data : null)
</script>

<button class="w-group w-row big w-tap" type="button" onclick={() => router.go('/ref')}>
  <span class="w-sq lg" style:--c="var(--w-sq-pink)"><I name="users" /></span>
  <span class="w-t">
    <b>{$t('app.tile_ref')}</b>
    <small>{stats ? $t('app.wallet_ref_stats', { n: stats.invited, amount: money($t, stats.earned, lang) }) : $t('app.wallet_ref_hint')}</small>
  </span>
  <I name="chev" chev />
</button>
