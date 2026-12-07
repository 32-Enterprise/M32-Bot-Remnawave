<script lang="ts">
  // Пусто в устройствах: телефон контуром и та же карта подписки, которая в него входит, и путь к подключению.
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import Card from './Card.svelte'
  import { monogram } from './format'
  import Icon from './Icon.svelte'

  interface Props {
    brand: string
  }
  let { brand }: Props = $props()
  const t = useT()
  const { router } = useApp()
</script>

<section class="empty rise d2">
  <div class="art" aria-hidden="true">
    <span class="phone"></span>
    <span class="slot"><Card material="brand" seed={3}><span class="mark">{monogram(brand)}</span></Card></span>
  </div>
  <h2 class="h">{$t('app.card_devices_empty')}</h2>
  <p class="p">{$t('app.card_devices_empty_hint')}</p>
  <button class="btn" type="button" onclick={() => router.go('/connect')}><Icon name="plus" />{$t('app.card_connect_device')}</button>
</section>

<style>
  .empty {
    display: grid;
    justify-items: center;
    padding-top: 40px;
    text-align: center;
  }
  .art {
    position: relative;
    width: 220px;
    height: 176px;
    margin-bottom: 16px;
  }
  /* Телефон обрезан снизу и тает в фон; карта наполовину вошла в экран, кромка телефона бросает на неё тень. */
  .phone {
    position: absolute;
    left: 50%;
    top: 58px;
    z-index: 2;
    width: 124px;
    height: 140px;
    margin-left: -62px;
    border-radius: 26px 26px 0 0;
    background: linear-gradient(to bottom, color-mix(in oklab, var(--accent) 10%, var(--surface)), var(--surface) 70%);
    box-shadow:
      inset 0 0 0 4px color-mix(in srgb, var(--text) 10%, var(--surface)),
      inset 0 0 0 5px var(--hair),
      0 -12px 18px -14px rgb(0 0 0 / 0.45);
    -webkit-mask-image: linear-gradient(to bottom, #000 45%, transparent 92%);
    mask-image: linear-gradient(to bottom, #000 45%, transparent 92%);
  }
  .phone::before {
    content: '';
    position: absolute;
    top: 12px;
    left: 50%;
    width: 34px;
    height: 10px;
    margin-left: -17px;
    border-radius: 5px;
    background: #000;
  }
  .slot {
    position: absolute;
    left: 50%;
    top: 0;
    z-index: 1;
    width: 132px;
    margin-left: -66px;
    transform: rotate(-6deg);
    animation: insert 2.8s 0.5s var(--ease) 3;
  }
  .slot :global(.plate) {
    border-radius: 10px;
  }
  .slot :global(.cin) {
    padding: 9px 11px;
  }
  .slot :global(.mark) {
    font-size: 20px;
  }
  @keyframes insert {
    0%,
    25% {
      transform: rotate(-6deg);
    }
    55% {
      transform: translateY(10px) rotate(-3deg);
    }
    85%,
    100% {
      transform: rotate(-6deg);
    }
  }
  .h {
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .p {
    max-width: 300px;
    margin: 8px auto 24px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-wrap: balance;
  }
  .btn {
    gap: 8px;
    padding: 0 24px;
  }
</style>
