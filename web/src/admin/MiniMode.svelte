<script lang="ts">
  import { modeWords, type Check, type Problem } from './miniappView'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'

  // Начало раздела «Mini App»: в каком режиме бот сейчас, одна кнопка переключения, что изменится и проверки
  // готовности. Переключает ядро (POST /miniapp/mode), здесь только вид и подписи.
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

<span class="state" class:on role="status"><i></i>{words.state}</span>
<h2 class="title">{words.title}</h2>
<p class="lead">
  Mini App открывает кабинет прямо в Telegram: подписка, оплата, устройства и друзья на одном экране. Включается одной кнопкой,
  выключается так же.
</p>

<section class="turn">
  <div class="top">
    <div class="grow"><b>Режим Mini App</b><small>Применится сразу для всех абонентов</small></div>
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
  .state {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 500;
  }
  .state i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--ink-3);
    box-shadow: 0 0 0 3px var(--fill-2);
  }
  .state.on i {
    background: var(--ok);
    box-shadow: 0 0 0 3px var(--soft-ok);
  }
  .title {
    margin: 12px 0 6px;
    font-size: 26px;
    font-weight: 600;
    line-height: 1.15;
    letter-spacing: -0.025em;
  }
  .lead {
    max-width: 520px;
    margin: 0;
    color: var(--ink-3);
    font-size: 14px;
    line-height: 1.5;
  }
  .turn {
    margin-top: 28px;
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
  .top b {
    display: block;
    font-size: 14px;
    font-weight: 600;
  }
  .top small {
    display: block;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .top button {
    flex: none;
    min-height: 34px;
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
