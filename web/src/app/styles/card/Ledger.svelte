<script lang="ts">
  // Выписка баланса: слева узкой колонкой когда, за что, сумма по правому краю. Приход цветом прихода, расход
  // с минусом. Без значков и без рамок, строки на волосяных линиях.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { HistoryItem } from '../../../lib/types.gen'

  interface Props {
    items: HistoryItem[]
    lang: string
    /** Подпись колонки времени: день на главной, часы внутри дня в истории. */
    when: (iso: string) => string
  }
  let { items, lang, when }: Props = $props()
  const t = useT()
</script>

<div class="ledger">
  {#each items as it, i (i)}
    <p class="c-row">
      <span class="when num">{when(it.created_at)}</span>
      <span class="what">{$t('app.reason_' + it.reason)}</span>
      <span class="sum num" class:plus={it.amount > 0}>{it.amount > 0 ? '+' : '−'}{money($t, Math.abs(it.amount), lang)}</span>
    </p>
  {/each}
</div>

<style>
  .c-row {
    display: grid;
    grid-template-columns: 56px minmax(0, 1fr) auto;
    align-items: baseline;
    gap: 12px;
    padding: 14px 0;
  }
  .c-row + .c-row {
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .when {
    color: var(--hint);
    font: 400 14px/20px var(--font);
  }
  .what {
    overflow: hidden;
    font: 400 16px/20px var(--font);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .sum {
    font: 500 16px/20px var(--font);
    letter-spacing: -0.01em;
    white-space: nowrap;
  }
  .plus {
    color: var(--ok);
  }
</style>
