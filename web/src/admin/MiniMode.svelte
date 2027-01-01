<script lang="ts">
  import { modeWords, type Check, type Problem } from './miniappView'
  import Badge from './ui/Badge.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'

  // Раздел «Режим» на «Бренде»: карточка режима. Заголовок говорит, что бот делает сейчас, метка состояния рядом,
  // одна кнопка переключения, ниже что изменится и проверки готовности. Переключает ядро (POST /miniapp/mode), здесь только вид и подписи.
  let {
    on,
    busy,
    checks,
    problem,
    note,
    onswitch,
  }: { on: boolean; busy: boolean; checks: Check[]; problem: Problem | null; note: string; onswitch: () => void } = $props()

  const words = $derived(modeWords(on))
</script>

<section class="turn">
  <div class="top">
    <div class="grow">
      <div class="hd">
        <h3 class="title">{words.title}</h3>
        <span class="state" role="status"><Badge tone={on ? 'ok' : 'muted'}>{words.state}</Badge></span>
      </div>
      <small>Режим Mini App, применится сразу для всех абонентов</small>
    </div>
    <button class:primary={!on} disabled={busy} onclick={onswitch}>{words.button}</button>
  </div>
  <ul class="will">
    {#each words.will as w (w)}<li><Icon name="check" size={14} /><span>{w}</span></li>{/each}
  </ul>
  {#if checks.length > 0}
    <ul class="ready" aria-label="Готовность">
      {#each checks as c (c.text)}
        <li class:bad={!c.ok}>
          <Icon name={c.ok ? 'check' : 'alert'} size={14} />
          {#if c.href}<a href={c.href}>{c.text}</a>{:else}{c.text}{/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>
{#if problem}<Note tone="danger">{problem.text}{problem.hint ? `. ${problem.hint}` : ''}</Note>{/if}
{#if note}<p class="ok done" role="status">{note}</p>{/if}

<style>
  .hd {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 10px;
  }
  .title {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .turn {
    overflow: hidden;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--sheet);
  }
  .top {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 20px 20px 18px;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  .top small {
    display: block;
    margin-top: 4px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .top button {
    flex: none;
    min-height: 36px;
    padding: 0 14px;
    font-size: 14px;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .will {
    display: grid;
    gap: 10px;
    padding: 16px 20px;
    border-top: 1px solid var(--rule-2);
    color: var(--ink-2);
    font-size: 13px;
  }
  .will li {
    display: flex;
    align-items: flex-start;
    gap: 10px;
  }
  .will li :global(svg) {
    flex: none;
    margin-top: 2px;
    color: var(--ink-3);
  }
  .ready {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 18px;
    padding: 12px 20px;
    border-top: 1px solid var(--rule-2);
    background: var(--fill-1);
    color: var(--ink-3-fill);
    font-size: 12px;
  }
  .ready li {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .ready li :global(svg) {
    color: var(--ok-fg);
  }
  .ready li.bad :global(svg) {
    color: var(--warn-fg);
  }
  .ready a {
    color: inherit;
  }
  .done {
    margin: 10px 0 0;
    font-size: 13px;
  }
  @media (max-width: 640px) {
    .top {
      flex-wrap: wrap;
    }
    .top button {
      width: 100%;
    }
  }
</style>
