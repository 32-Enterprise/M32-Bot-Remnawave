<script lang="ts">
  // Поле ввода с подписью сверху и пояснением или ошибкой снизу. Без label подпись только для чтения с экрана
  // (placeholder или aria). Ошибка ставит aria-invalid и связывает текст с полем.
  let {
    value = $bindable(''),
    id,
    label = '',
    hint = '',
    error = '',
    type = 'text',
    placeholder = '',
    inputmode,
    autocomplete,
    disabled = false,
    oninput,
  }: {
    value?: string
    id: string
    label?: string
    hint?: string
    error?: string
    type?: 'text' | 'search' | 'email' | 'url' | 'number' | 'password'
    placeholder?: string
    inputmode?: 'text' | 'numeric' | 'decimal' | 'email' | 'url' | 'search'
    autocomplete?: 'off' | 'on'
    disabled?: boolean
    oninput?: (value: string) => void
  } = $props()

  const note = $derived(error || hint)
</script>

<div class="field">
  {#if label}<label for={id}>{label}</label>{/if}
  <input
    {id}
    {type}
    {placeholder}
    {inputmode}
    {autocomplete}
    {disabled}
    aria-label={label ? undefined : placeholder || undefined}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={note ? `${id}-note` : undefined}
    bind:value
    oninput={(e) => oninput?.(e.currentTarget.value)}
  />
  {#if note}<small id="{id}-note" class:err={!!error}>{note}</small>{/if}
</div>
