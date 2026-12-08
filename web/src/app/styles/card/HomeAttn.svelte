<script lang="ts">
  // Строка внимания под картой, как подпись к ней: подписка скоро кончится, идёт мягкий доступ или кончилась.
  // Слова цветом состояния, без коробки и своей кнопки: «Продлить» стоит в ряду действий и там выделен.
  import { useT } from '../../../lib/context'
  import type { SubView } from '../../../lib/types.gen'
  import type { HomeKind } from '../../model/home'

  interface Props {
    sub: SubView
    kind: HomeKind
    /** Сколько устройств остановится; null, пока не знаем или раздел выключен. */
    devices: number | null
  }
  let { sub, kind, devices }: Props = $props()
  const t = useT()

  const ended = $derived(kind === 'expired')
  const title = $derived(ended ? $t('app.card_ended') : sub.state === 'grace' ? $t('app.home_status_grace') : $t('app.card_ending'))
  const hint = $derived(ended ? $t('app.card_ended_hint') : devices ? $t('app.card_ending_devices', { n: devices }) : $t('app.card_ending_hint'))
</script>

<p class="attn rise d2" class:ended role="status"><b>{title}</b>{hint}</p>

<style>
  .attn {
    margin: 20px 0 0;
    color: var(--hint);
    font: 400 15px/21px var(--font);
    text-wrap: pretty;
  }
  b {
    display: block;
    color: var(--warn);
    font: 600 16px/22px var(--font);
    letter-spacing: -0.01em;
  }
  .ended b {
    color: var(--danger);
  }
</style>
