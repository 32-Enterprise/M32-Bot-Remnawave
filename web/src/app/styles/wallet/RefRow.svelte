<script lang="ts">
  // Строка «Пригласить друзей» на главной: сколько пришло и сколько получено (деньги или дни по режиму бонуса),
  // пока никого нет, за что бонус.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { refLoader, refTile } from '../../model/data'
  import I from './I.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const ref = refLoader(app)
  const r = $derived($ref.status === 'ready' ? $ref.data : null)
  const line = $derived.by(() => {
    if (!r || r.invited === 0) return refTile(r, $t, 'app.wallet_ref_hint', 'app.wallet_ref_hint_days')
    if (r.reward === 'days') return $t('app.wallet_ref_stats_days', { n: r.invited, days: r.earned_days })
    return $t('app.wallet_ref_stats', { n: r.invited, amount: money($t, r.earned, lang) })
  })
</script>

<button class="w-group w-row big w-tap" type="button" onclick={() => router.go('/ref')}>
  <span class="w-sq lg" style:--c="var(--w-sq-pink)"><I name="users" /></span>
  <span class="w-t">
    <b>{$t('app.tile_ref')}</b>
    <small>{line}</small>
  </span>
  <I name="chev" chev />
</button>
