<script lang="ts">
  import PayActions from './PayActions.svelte'
  import type { PayRow } from './paymentsView'
  import Badge from './ui/Badge.svelte'
  import DataTable, { type Col } from './ui/DataTable.svelte'
  import type { CardView } from './userCardView'

  // Вкладка «Платежи» карточки абонента: платежи со статусами и кнопками по флагам сервера, ниже движения денег.
  let { view, ondone }: { view: CardView; ondone: (note: string, error: string) => void } = $props()

  type Move = CardView['ledger'][number]
  const acts = $derived(view.payments.some((p) => p.canConfirm || p.canRefund))

  const payCols = $derived<Col<PayRow>[]>([
    { id: 'gw', label: 'Касса', main: true, cell: gateway },
    { id: 'status', label: 'Статус', cell: status },
    { id: 'sum', label: 'Сумма', num: true, text: (p) => p.amount },
    ...(acts ? [{ id: 'acts', label: '', cell: payActs }] : []),
  ])
  const moveCols: Col<Move>[] = [
    { id: 'reason', label: 'Причина', main: true, cell: reason },
    { id: 'sum', label: 'Сумма', num: true, text: (e) => e.amount },
  ]
</script>

{#snippet gateway(p: PayRow)}<span class="two"><b>{p.gateway}</b><small>{p.created}</small></span>{/snippet}
{#snippet status(p: PayRow)}<Badge tone={p.tone}>{p.status}</Badge>{#if p.partRefund}<small class="part">{p.partRefund}</small>{/if}{/snippet}
{#snippet payActs(p: PayRow)}{#if p.canConfirm || p.canRefund}<PayActions {p} {ondone} />{/if}{/snippet}
{#snippet reason(e: Move)}<span class="two"><b>{e.reason}</b><small>{e.comment ? `${e.comment}, ` : ''}{e.when}</small></span>{/snippet}

<section aria-label="Платежи">
  <DataTable cols={payCols} rows={view.payments} key={(p) => p.id} label="Платежи абонента" more={null} empty="Платежей не было" />
</section>

<section aria-labelledby="u-moves">
  <h2 id="u-moves">Движения денег</h2>
  <DataTable cols={moveCols} rows={view.ledger} key={(e) => e.id} label="Движения денег" more={null} empty="Движений не было" />
</section>

<style>
  section + section {
    margin-top: 28px;
  }
  h2 {
    margin: 0 0 8px;
  }
  .two {
    display: block;
    padding-block: 8px;
  }
  .two b {
    display: block;
    font-weight: 500;
  }
  .two small,
  .part {
    display: block;
    color: var(--ink-3);
    font-size: 12px;
  }
  .part {
    margin-top: 4px;
  }
</style>
