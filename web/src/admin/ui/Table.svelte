<script lang="ts" generics="T">
  import type { Snippet } from 'svelte'

  // Таблица данных. Подпись колонки уходит в data-label каждой ячейки: на телефоне строка становится карточкой.
  // Колонка берёт текст из text или рисует ячейку сниппетом cell. num выравнивает цифры вправо, nowrap держит
  // дату и метку в одну строку, wrap отдаёт колонке остаток ширины и рвёт длинные слова (текст, подробности).
  // Пустая таблица показывает empty и, если есть, кнопку первого действия emptyAction.
  interface Col {
    label: string
    num?: boolean
    nowrap?: boolean
    wrap?: boolean
    text?: (row: T) => string
    cell?: Snippet<[T]>
  }

  let {
    cols,
    rows,
    key,
    empty = 'Пока пусто',
    emptyAction,
  }: { cols: Col[]; rows: T[]; key: (row: T) => string | number; empty?: string; emptyAction?: Snippet } = $props()
</script>

<table class="tbl">
  <thead>
    <tr>{#each cols as c (c.label)}<th class:num={c.num}>{c.label}</th>{/each}</tr>
  </thead>
  <tbody>
    {#each rows as row (key(row))}
      <tr>
        {#each cols as c (c.label)}
          <td data-label={c.label} class:num={c.num} class:nowrap={c.nowrap} class:wrap={c.wrap}
            >{#if c.cell}{@render c.cell(row)}{:else}{c.text?.(row) ?? ''}{/if}</td
          >
        {/each}
      </tr>
    {:else}
      <tr>
        <td data-label="" class="empty" colspan={cols.length}
          ><span class="empty-text">{empty}</span>{#if emptyAction}<span class="empty-action">{@render emptyAction()}</span>{/if}</td
        >
      </tr>
    {/each}
  </tbody>
</table>
