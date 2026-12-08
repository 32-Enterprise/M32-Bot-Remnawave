<script lang="ts">
  import type { AdminDesignPreview } from '../lib/types.gen'
  import { richBlocks, type PBlock, type PText } from './richView'

  let { preview, photo = '' }: { preview: AdminDesignPreview; photo?: string } = $props()
  const blocks = $derived(richBlocks(preview.blocks))
</script>

{#snippet text(t: PText)}
  {#if t.kind === 'plain'}{t.text}{:else if t.kind === 'list'}{#each t.items as x, i (i)}{@render text(x)}{/each}{:else if t.kind === 'link'}<a
      href={t.url}
      target="_blank"
      rel="noreferrer">{@render text(t.inner)}</a
    >{:else if t.kind === 'date'}<span class="date" title="Подставит Telegram по времени абонента">{t.text}</span>{:else if t.kind === 'emoji'}<span
      class="premium"
      title="Premium-эмодзи">{t.alt}</span
    >{:else}<span class={t.kind}>{@render text(t.inner)}</span>{/if}
{/snippet}

{#snippet block(b: PBlock)}
  {#if b.kind === 'p'}<p>{@render text(b.text)}</p>
  {:else if b.kind === 'h'}<p class="h h{b.size}">{@render text(b.text)}</p>
  {:else if b.kind === 'footer'}<p class="foot">{@render text(b.text)}</p>
  {:else if b.kind === 'hr'}<hr />
  {:else if b.kind === 'quote'}<blockquote>{#each b.blocks as x, i (i)}{@render block(x)}{/each}</blockquote>
  {:else if b.kind === 'details'}<details><summary>{@render text(b.summary)}</summary>{#each b.blocks as x, i (i)}{@render block(x)}{/each}</details>
  {:else if b.kind === 'table'}
    <div class="table" class:striped={b.striped}>
      {#each b.rows as row, i (i)}
        <div class="tr">{#each row as cell, j (j)}<span class="td" style:text-align={cell.align}>{@render text(cell.text)}</span>{/each}</div>
      {/each}
    </div>
  {/if}
{/snippet}

<div class="tg">
  <div class="msg">
    {#if preview.photo}
      {#if photo}<img src={photo} alt="Фото экрана" />{:else}<div class="ph">Фото экрана</div>{/if}
    {/if}
    {#each blocks as b, i (i)}{@render block(b)}{/each}
  </div>
  {#each preview.rows as row, i (i)}
    <div class="kb">
      {#each row as btn, j (j)}
        <span class="key {btn.style}" title={btn.url || btn.action}>
          {#if btn.icon}<span class="premium" title="Premium-эмодзи {btn.icon}">★</span>{/if}{btn.text}{#if btn.url}&nbsp;↗{/if}
        </span>
      {/each}
    </div>
  {/each}
</div>

<style>
  .tg {
    max-width: 380px;
    padding: 12px;
    border-radius: 12px;
    background: #8fb0c9;
    font-size: 14px;
  }
  .msg {
    background: #fff;
    color: #111;
    border-radius: 10px;
    padding: 8px 10px;
    overflow: hidden;
  }
  .msg img,
  .ph {
    display: block;
    width: calc(100% + 20px);
    margin: -8px -10px 8px;
    max-height: 220px;
    object-fit: cover;
  }
  .ph {
    height: 120px;
    background: #d6dee6;
    display: grid;
    place-items: center;
    color: #556;
  }
  p {
    margin: 0 0 6px;
    white-space: pre-wrap;
  }
  .h {
    font-weight: 700;
  }
  .h1,
  .h2 {
    font-size: 17px;
  }
  .msg a {
    color: #2a6db0;
  }
  .foot {
    color: #5f6170;
    font-size: 12px;
  }
  .table {
    margin: 0 0 6px;
  }
  .tr {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
  }
  .td {
    padding: 3px 6px;
  }
  .striped .tr:nth-child(odd) {
    background: #f0f3f6;
  }
  blockquote {
    margin: 0 0 6px;
    padding-left: 8px;
    border-left: 3px solid #4a90d9;
  }
  .bold {
    font-weight: 700;
  }
  .italic {
    font-style: italic;
  }
  .underline {
    text-decoration: underline;
  }
  .strikethrough {
    text-decoration: line-through;
  }
  .code {
    font-family: ui-monospace, monospace;
    background: #eef;
  }
  .spoiler {
    background: #999;
    color: transparent;
  }
  .date {
    border-bottom: 1px dotted #888;
  }
  .kb {
    display: flex;
    gap: 4px;
    margin-top: 4px;
  }
  /* Кнопка клавиатуры своим классом, не .btn: общий .btn админки давал ей рамку и тень, а в тёмной теме тёмный
     текст accent-text на синем Telegram. Превью рисует Telegram, палитра бренда его не красит. Цвета кнопок
     чуть темнее, чем у Telegram: белый текст 13px читается с контрастом от 4,5. */
  .key {
    flex: 1;
    text-align: center;
    padding: 7px 4px;
    border-radius: 8px;
    background: rgba(0, 0, 0, 0.34);
    color: #fff;
    font-size: 13px;
  }
  .key.primary {
    background: #2a72cc;
  }
  .key.success {
    background: #248541;
  }
  .key.danger {
    background: #c83b37;
  }
  .premium {
    margin-right: 3px;
  }
</style>
