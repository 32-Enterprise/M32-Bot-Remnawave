<script lang="ts">
  // Строка выписки: причина и под ней дата или время, сумма со знаком по правому краю. Без значков: суммы читаются
  // столбцом, как в банковской выписке.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { HistoryItem } from '../../../../lib/types.gen'

  interface Props {
    item: HistoryItem
    lang: string
    /** Строка под причиной: дата на главной, время в истории по дням. */
    note: string
  }
  let { item, lang, note }: Props = $props()
  const t = useT()
</script>

<li class="op">
  <span class="what"><span class="t">{$t('app.reason_' + item.reason)}</span><span class="s">{note}</span></span>
  <span class="sum num" class:plus={item.amount > 0}>{item.amount > 0 ? '+' : '−'}{money($t, Math.abs(item.amount), lang)}</span>
</li>

<style>
  .op {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 16px;
    padding: 12px 4px;
  }
  .op:not(:first-child) {
    border-top: 1px solid var(--au-hair);
  }
  .what {
    min-width: 0;
  }
  .t,
  .s {
    display: block;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .t {
    font-size: 16px;
    font-weight: 450;
  }
  .s {
    margin-top: 2px;
    color: var(--hint);
    font-size: 13px;
  }
  .sum {
    flex: none;
    font-size: 16px;
    font-weight: 550;
    font-variant-numeric: tabular-nums;
  }
  .plus {
    color: var(--ok-on-tone);
  }
</style>
