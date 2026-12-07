<script lang="ts">
  // Пустой список устройств: устройство в кругах света с плюсом, что делать и кнопка подключения.
  import { useT } from '../../../../lib/context'
  import { useApp } from '../../../context'
  import Icon from '../ui/Icon.svelte'

  interface Props {
    /** Мест по тарифу; 0 без лимита или без подписки. */
    max: number
  }
  let { max }: Props = $props()
  const t = useT()
  const { router } = useApp()
</script>

<section class="empty au-rise au-d1">
  <div class="art" aria-hidden="true">
    <span class="rings"></span>
    <span class="dev"><Icon name="phone" size={34} stroke={1.5} /></span>
    <span class="plus"><Icon name="plus" size={16} stroke={2.4} /></span>
  </div>
  <h2>{$t('app.aura_devices_empty')}</h2>
  <p>{$t('app.aura_devices_empty_hint')}</p>
  <button class="btn wide" type="button" onclick={() => router.go('/connect')}>{$t('app.aura_add_device')}</button>
  {#if max > 0}<p class="limit">{$t('app.aura_devices_limit', { n: max })}</p>{/if}
</section>

<style>
  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    margin-top: 40px;
    padding: 0 8px;
    text-align: center;
  }
  .art {
    position: relative;
    width: 200px;
    height: 168px;
    display: grid;
    place-items: center;
  }
  .rings {
    position: absolute;
    inset: -40px;
    background:
      repeating-radial-gradient(circle, transparent 0 27px, color-mix(in srgb, var(--accent) 28%, transparent) 27px 28px),
      radial-gradient(circle, color-mix(in srgb, var(--accent) 22%, transparent), transparent 60%);
    mask: radial-gradient(circle, #000 25%, transparent 70%);
  }
  .dev {
    position: relative;
    width: 76px;
    height: 76px;
    display: grid;
    place-items: center;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise), 0 18px 36px -16px color-mix(in srgb, var(--accent) 60%, transparent);
  }
  .plus {
    position: absolute;
    left: calc(50% + 24px);
    top: calc(50% + 20px);
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--au-fill);
    box-shadow: 0 0 0 3px var(--bg);
    color: var(--au-on-fill);
  }
  h2 {
    margin-top: 16px;
    font-size: 22px;
    line-height: 1.2;
    font-weight: 600;
    letter-spacing: -0.025em;
    text-wrap: balance;
  }
  p {
    max-width: 32ch;
    margin-top: 8px;
    color: var(--hint);
    font-size: 15px;
    line-height: 1.45;
    text-wrap: pretty;
  }
  .btn {
    margin-top: 24px;
  }
  .limit {
    margin-top: 14px;
    font-size: 13px;
  }
</style>
