<script lang="ts">
  import type { AdminSetup, AdminSetupCheck } from '../lib/types.gen'
  import { api, errText } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { partView, setupNote, setupSteps, type PartView } from './setupView'
  import Badge from './ui/Badge.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'

  // Первая настройка: пять шагов одним списком, у шага номер, что сделать, состояние и кнопка на экран, где он
  // делается. Отмечает шаг ядро по тому, что уже настроено: сделал на своём экране, вернулся, шаг уже «Готово».
  // Проверку бота запускает кнопка этого экрана, итог по частям под шагом. Внизу тихая «Скрыть настройку».
  let setup = $state<AdminSetup | null>(null)
  let parts = $state<PartView[]>([])
  let error = $state('')
  let busy = $state(false)
  const steps = $derived(setup ? setupSteps(setup) : [])

  $effect(() => {
    api<AdminSetup>('GET', '/setup')
      .then((s) => (setup = s))
      .catch((e: unknown) => (error = errText(e)))
  })

  async function run(what: () => Promise<void>) {
    error = ''
    busy = true
    try {
      await what()
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  const check = () =>
    run(async () => {
      const res = await api<AdminSetupCheck>('POST', '/setup/check')
      setup = res.setup
      parts = res.parts.map(partView)
    })

  // Скрытая настройка не открывается при входе и не стоит в «Нужно внимание»: дальше «Сводка».
  const hide = () =>
    run(async () => {
      setup = await api<AdminSetup>('POST', '/setup/hide')
      if (menuLive.data) menuLive.data.setup_left = null
      location.hash = place('overview')
    })
</script>

<ScreenHead title="Первая настройка" note={setup ? setupNote(setup) : ''} />

<div class="column">
  {#if error}<Note tone="danger">{error}</Note>{/if}
  {#if setup}
    {#if setup.left === 0}
      <Note>Все шаги сделаны, на «Сводке» первой настройки больше нет.</Note>
    {:else if !setup.shown}
      <Note>На «Сводке» первой настройки больше нет. Шаги можно доделать здесь.</Note>
    {/if}
    <section class="box">
      <ol class="steps">
        {#each steps as s (s.key)}
          <li class:done={s.done}>
            <span class="n" aria-hidden="true">
              {#if s.done}<Icon name="check" size={14} />{:else}{s.n}{/if}
            </span>
            <div class="txt">
              <b>{s.title}</b>
              <p>{s.text}</p>
              {#if s.key === 'check' && parts.length}
                <ul class="parts" role="status">
                  {#each parts as p (p.key)}
                    <li class:ok={p.ok} class:err={!p.ok}><Icon name={p.ok ? 'check' : 'x'} size={14} />{p.text}</li>
                  {/each}
                </ul>
              {/if}
            </div>
            <div class="act">
              <Badge tone={s.done ? 'ok' : 'muted'}>{s.done ? 'Готово' : 'Нужно'}</Badge>
              {#if s.href}
                <a class="btn sm" class:primary={s.next} href={s.href}>{s.action}</a>
              {:else}
                <button class="btn sm" class:primary={s.next} disabled={busy} onclick={check}>{s.action}</button>
              {/if}
            </div>
          </li>
        {/each}
      </ol>
    </section>
    {#if setup.shown}
      <p class="hide"><button class="quiet" disabled={busy} onclick={hide}>Скрыть настройку</button></p>
    {/if}
  {/if}
</div>

<style>
  /* Пояснение и шаги одной шириной: строка-пояснение не тянется на весь экран рядом с узким списком. */
  .column {
    max-width: 760px;
  }
  .steps {
    display: grid;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  /* Шаг строкой: номер, что сделать, справа состояние и кнопка. Сделанный шаг тише: номер сменяется галочкой,
     название обычным начертанием. На телефоне кнопка уходит под текст. */
  .steps > li {
    display: grid;
    grid-template-columns: 28px minmax(0, 1fr) auto;
    gap: 6px 14px;
    align-items: start;
    padding: 16px 0;
    border-top: 1px solid var(--rule);
  }
  .steps > li:first-child {
    padding-top: 0;
    border-top: 0;
  }
  .steps > li:last-child {
    padding-bottom: 0;
  }
  .n {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border: 1px solid var(--line);
    border-radius: 50%;
    color: var(--ink-2);
    font-size: 13px;
    font-variant-numeric: tabular-nums;
  }
  .done .n {
    border-color: var(--ok);
    color: var(--ok-fg);
  }
  .txt {
    display: grid;
    gap: 2px;
    min-width: 0;
  }
  b {
    font-weight: 600;
  }
  .done b {
    font-weight: 500;
  }
  .txt p {
    margin: 0;
    color: var(--ink-2);
  }
  .act {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 28px;
  }
  .parts {
    display: grid;
    gap: 4px;
    margin: 8px 0 0;
    padding: 0;
    list-style: none;
  }
  .parts li {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .parts .ok {
    color: var(--ok-fg);
  }
  .parts .err {
    color: var(--danger-fg);
  }
  .hide {
    margin: 12px 0 0;
  }
  @media (max-width: 640px) {
    .steps > li {
      grid-template-columns: 28px minmax(0, 1fr);
    }
    .act {
      grid-column: 2;
    }
  }
</style>
