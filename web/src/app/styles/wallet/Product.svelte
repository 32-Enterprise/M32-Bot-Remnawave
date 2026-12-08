<script lang="ts">
  // Знак сервиса в шторке подтверждения: иконка бренда, на нижнем крае цена.
  import Logo from '../../ui/Logo.svelte'

  interface Props {
    /** Цена словами; пусто: без цены. */
    price?: string
  }
  let { price = '' }: Props = $props()
</script>

<div class="product">
  <Logo size={96} />
  {#if price}<span class="price w-num">{price}</span>{/if}
</div>

<style>
  .product {
    position: relative;
    width: 96px;
    height: 96px;
    margin: 4px auto 0;
    border-radius: 28px;
    background: var(--w-primary);
  }
  /* Цена сидит на нижнем крае знака, отделена кольцом цвета шторки. */
  .price {
    position: absolute;
    left: 50%;
    bottom: -12px;
    padding: 2px 10px;
    border-radius: 12px;
    background: var(--text);
    color: var(--w-card);
    box-shadow: 0 0 0 3px var(--w-card);
    font-size: 15px;
    line-height: 20px;
    font-weight: 700;
    white-space: nowrap;
    transform: translateX(-50%);
  }
</style>
