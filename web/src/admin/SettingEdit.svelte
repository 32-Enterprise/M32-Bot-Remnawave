<script lang="ts">
  import { settingInput, type SettingView } from './configView'
  import SquadPick from './SquadPick.svelte'
  import Icon from './ui/Icon.svelte'
  import { rubField } from './ui/money'

  // Правка строки «Настроек» под строкой: поле по типу (рубли, число, текст, секрет, список вариантов, сквады панели) и полоса с тем, когда значение
  // начнёт действовать, «По умолчанию», «Отмена» и «Сохранить». Enter и ⌘↵ сохраняют, Esc закрывает.
  let {
    s,
    busy,
    onsave,
    onreset,
    onclose,
  }: { s: SettingView; busy: boolean; onsave: (value: string) => void; onreset: () => void; onclose: () => void } = $props()

  let text = $state('')

  // Поле заполняется значением строки: деньги рублями, секрет пустым.
  $effect(() => {
    text = s.isMoney && s.input !== '' ? rubField(Number(s.input)) : s.input
  })

  const value = $derived(settingInput(s, text))
  const dirty = $derived(value !== null && value !== s.input && !(s.secret && text === ''))
  const hint = $derived(
    s.needsYes ? 'Сохранится после «Да» владельца в боте' : s.restart ? 'Применится после перезапуска службы' : 'Действует сразу, без «Да»',
  )

  function save(e: SubmitEvent) {
    e.preventDefault()
    if (dirty && value !== null) onsave(value)
  }

  function keys(e: KeyboardEvent & { currentTarget: HTMLInputElement | HTMLSelectElement }) {
    if (e.key === 'Escape') {
      e.preventDefault()
      onclose()
    } else if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault()
      e.currentTarget.form?.requestSubmit()
    }
  }
</script>

<form class="editor" onsubmit={save}>
  {#if s.isSquads}
    <SquadPick bind:text id={'set-' + s.key} label={s.label} onkeydown={keys} />
  {:else}
    <div class="input" class:rub={s.isMoney}>
      {#if s.choices.length}
        <!-- svelte-ignore a11y_autofocus -->
        <select id={'set-' + s.key} autofocus aria-label={s.label} value={text} onchange={(e) => (text = e.currentTarget.value)} onkeydown={keys}>
          {#each s.choices as c (c.value)}<option value={c.value}>{c.label}</option>{/each}
        </select>
      {:else}
        <!-- svelte-ignore a11y_autofocus -->
        <input
          id={'set-' + s.key}
          autofocus
          type={s.isMoney ? 'text' : s.inputType}
          inputmode={s.isMoney ? 'decimal' : undefined}
          placeholder={s.placeholder}
          autocomplete="off"
          aria-label={s.label}
          aria-invalid={value === null}
          bind:value={text}
          onkeydown={keys}
        />
      {/if}
      {#if s.isMoney}<span class="unit" aria-hidden="true">₽</span>{/if}
    </div>
  {/if}
  {#if s.isMoney && value === null}<p class="err">Сумма в рублях, например 199 или 199,50</p>{/if}
  <div class="savebar">
    <span class="grow"><Icon name={s.needsYes ? 'lock' : s.restart ? 'refresh' : 'eye'} size={14} />{hint}</span>
    {#if s.changed}<button type="button" class="quiet" disabled={busy} onclick={onreset}>По умолчанию</button>{/if}
    <button type="button" class="quiet" onclick={onclose}>Отмена</button>
    <button class="primary" disabled={busy || !dirty}>Сохранить<span class="kbd" aria-hidden="true">⌘↵</span></button>
  </div>
</form>

<style>
  .editor {
    display: grid;
    gap: 8px;
    padding: 0 16px;
  }
  .input {
    position: relative;
    max-width: 520px;
  }
  .input input,
  .input select {
    width: 100%;
  }
  .input.rub input {
    padding-right: 28px;
    font-variant-numeric: tabular-nums;
  }
  .unit {
    position: absolute;
    top: 50%;
    right: 10px;
    color: var(--ink-3);
    transform: translateY(-50%);
  }
  .err {
    margin: 0;
  }
  .savebar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin: 6px -16px 0;
    padding: 10px 16px;
    border-top: 1px solid var(--rule-2);
    background: var(--fill-1);
    color: var(--ink-3-fill);
    font-size: 12px;
  }
  .grow {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 6px;
    min-width: 200px;
  }
  button {
    min-height: 26px;
    padding: 0 9px;
  }
  .kbd {
    height: 17px;
    margin-right: -4px;
    border-color: color-mix(in srgb, var(--accent-text) 40%, transparent);
    background: none;
    color: inherit;
  }
  @media (max-width: 640px) {
    .editor {
      padding-inline: 14px;
    }
    .savebar {
      margin-inline: -14px;
      padding-inline: 14px;
    }
  }
</style>
