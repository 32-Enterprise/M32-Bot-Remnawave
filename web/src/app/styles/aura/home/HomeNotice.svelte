<script lang="ts">
  // Плашка предупреждения «Света» под сценой: свет цвета повода из угла, значок в круге, суть, пояснение и своя
  // кнопка пилюлей, как метка состояния. Что предупреждать, решает модель (homeNotice); повода нет, плашки нет.
  // На телефоне кнопка уходит под текст, к его левому краю.
  import { useT } from '../../../../lib/context'
  import { haptic } from '../../../../lib/telegram'
  import type { MeResponse } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { homeNotice } from '../../../model/notice'
  import Icon from '../ui/Icon.svelte'

  interface Props {
    me: MeResponse
    /** Сколько устройств у абонента; null, пока не знаем или раздел выключен. */
    devices: number | null
  }
  let { me, devices }: Props = $props()
  const t = useT()
  const app = useApp()
  const n = $derived(homeNotice(me, devices))

  function go(to: string) {
    haptic(app.tg, 'light')
    app.router.go(to)
  }
</script>

{#if n}
  <div class="wrap au-rise au-d5">
    <div class="notice {n.tone}" role="status">
      <span class="ic"><Icon name={n.kind === 'no_devices' ? 'plug' : 'alert'} size={20} /></span>
      <p><b>{$t(n.title.key, n.title.vars)}</b>{$t(n.text.key, n.text.vars)}</p>
      <button class="go au-press" type="button" onclick={() => go(n.action.to)}>{$t(n.action.key)}</button>
    </div>
  </div>
{/if}

<style>
  .wrap {
    container-type: inline-size;
    margin-top: 24px;
  }
  .notice {
    --tone: var(--warn);
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
    padding: 14px 14px 14px 16px;
    border-radius: var(--au-r-card);
    background:
      radial-gradient(120% 160% at 0% 0%, color-mix(in srgb, var(--tone) 16%, transparent), transparent 62%),
      var(--surface);
    box-shadow: var(--au-raise);
  }
  .danger {
    --tone: var(--danger);
  }
  .accent {
    --tone: var(--accent);
  }
  .ic {
    align-self: flex-start;
    width: 36px;
    height: 36px;
    flex: none;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: color-mix(in srgb, var(--tone) 16%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--tone) 26%, transparent);
    color: var(--tone);
  }
  p {
    flex: 1 1 160px;
    margin: 0;
    color: var(--hint);
    font: 400 14px/20px var(--font);
    text-wrap: pretty;
  }
  b {
    display: block;
    margin-bottom: 2px;
    color: var(--text);
    font: 600 16px/22px var(--font);
    letter-spacing: -0.01em;
  }
  .go {
    appearance: none;
    flex: none;
    height: 36px;
    padding: 0 16px;
    border: 0;
    border-radius: 18px;
    background: color-mix(in srgb, var(--tone) 14%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--tone) 24%, transparent);
    color: var(--text);
    font: 600 14px/1 var(--font);
  }
  .accent .go {
    background: var(--accent);
    box-shadow: none;
    color: var(--accent-text);
  }
  @container (max-width: 419px) {
    p {
      flex-basis: calc(100% - 48px);
    }
    .go {
      margin-left: 48px;
    }
  }
</style>
