<script lang="ts">
  // Кому покупка: себе или в подарок. Переключатель только там, где подарки включены.
  import { useT } from '../../../../lib/context'
  import Icon from '../ui/Icon.svelte'

  interface Props {
    gift: boolean
    onpick: (gift: boolean) => void
  }
  let { gift, onpick }: Props = $props()
  const t = useT()
</script>

<div class="seg au-rise au-d1" role="tablist" aria-label={$t('app.aura_whom')}>
  <button class:on={!gift} role="tab" aria-selected={!gift} type="button" onclick={() => onpick(false)}>{$t('app.aura_for_me')}</button>
  <button class:on={gift} role="tab" aria-selected={gift} type="button" onclick={() => onpick(true)}><Icon name="gift" size={16} stroke={2} />{$t('app.aura_as_gift')}</button>
</div>

<style>
  .seg {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 2px;
    margin-top: 20px;
    padding: 3px;
    border-radius: var(--au-r-ctl);
    background: var(--au-veil-1);
    box-shadow: inset 0 0 0 1px var(--au-hair);
  }
  button {
    appearance: none;
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    height: 36px;
    border: 0;
    border-radius: 11px;
    background: transparent;
    color: var(--hint-on-tone);
    font: 500 15px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
  }
  /* Касание выше и ниже кнопки тоже её: вместе с полями переключателя не меньше 44 px. */
  button::after {
    content: '';
    position: absolute;
    inset: -4px 0;
  }
  .on {
    background: var(--surface);
    box-shadow: 0 1px 2px color-mix(in srgb, black 12%, transparent), 0 0 0 1px var(--au-hair);
    color: var(--text);
  }
</style>
