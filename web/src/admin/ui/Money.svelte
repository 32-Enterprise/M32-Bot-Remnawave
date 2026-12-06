<script lang="ts">
  import { untrack } from 'svelte'
  import { parseRub, rubField } from './money'

  // Поле суммы в рублях. Наружу отдаёт копейки (kop), пока ввод не разобран, kop равен null и поле подсвечено.
  let {
    kop = $bindable(null),
    label,
    id,
    hint = '',
  }: { kop?: number | null; label: string; id: string; hint?: string } = $props()

  let text = $state('')
  let bad = $state(false)

  // Сумму поменяли снаружи (форма сброшена или загружена): поле показывает её. Свой ввод не перетирается.
  $effect(() => {
    const k = kop
    untrack(() => {
      if (parseRub(text) !== k) {
        text = rubField(k)
        bad = false
      }
    })
  })

  function input() {
    const v = parseRub(text)
    bad = text.trim() !== '' && v === null
    kop = v
  }
</script>

<div class="field">
  <label for={id}>{label}</label>
  <div class="money">
    <input {id} inputmode="decimal" autocomplete="off" bind:value={text} oninput={input} aria-invalid={bad} aria-describedby={id + '-hint'} />
    <span class="unit" aria-hidden="true">₽</span>
  </div>
  <small id={id + '-hint'} class:err={bad}>{bad ? 'Сумма в рублях, например 199 или 199,50' : hint}</small>
</div>

<style>
  .money {
    position: relative;
    display: flex;
  }
  .money input {
    width: 100%;
    padding-right: 28px;
    font-variant-numeric: tabular-nums;
  }
  .unit {
    position: absolute;
    right: 10px;
    top: 50%;
    transform: translateY(-50%);
    color: var(--hint);
  }
</style>
