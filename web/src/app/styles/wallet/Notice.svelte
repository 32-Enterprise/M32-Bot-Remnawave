<script lang="ts">
  // Плашка предупреждения «Кошелька» первой в листе: квадрат цвета повода, как у строк вида, суть, пояснение
  // и своя кнопка. Что предупреждать, решает модель (homeNotice); повода нет, плашки нет. На телефоне кнопка
  // уходит под текст, к его левому краю.
  import { useT } from '../../../lib/context'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { homeNotice } from '../../model/notice'
  import I from './I.svelte'

  interface Props {
    me: MeResponse
    /** Сколько устройств у абонента; null, пока не знаем или раздел выключен. */
    devices: number | null
  }
  let { me, devices }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const n = $derived(homeNotice(me, devices))
</script>

{#if n}
  <div class="wrap">
    <div class="w-group notice {n.tone}" role="status">
      <span class="w-sq lg"><I name={n.kind === 'no_devices' ? 'plug' : 'alert'} /></span>
      <p><b>{$t(n.title.key, n.title.vars)}</b>{$t(n.text.key, n.text.vars)}</p>
      <button class="go w-tap" type="button" onclick={() => router.go(n.action.to)}>{$t(n.action.key)}</button>
    </div>
  </div>
{/if}

<style>
  .wrap {
    container-type: inline-size;
    margin-bottom: 8px;
  }
  .notice {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
    padding: 14px 14px 14px 16px;
  }
  .warn .w-sq {
    --c: var(--w-sq-orange);
  }
  .danger .w-sq {
    --c: var(--w-sq-red);
  }
  .w-sq {
    align-self: flex-start;
  }
  p {
    flex: 1 1 160px;
    margin: 0;
    color: var(--hint);
    font-size: 15px;
    line-height: 20px;
    text-wrap: pretty;
  }
  b {
    display: block;
    margin-bottom: 2px;
    color: var(--text);
    font-size: 17px;
    line-height: 22px;
    font-weight: 600;
    letter-spacing: -0.01em;
  }
  .go {
    flex: none;
    height: 36px;
    padding: 0 16px;
    border-radius: 18px;
    background: var(--w-fill);
    color: var(--text);
    font-size: 15px;
    font-weight: 600;
  }
  .accent .go {
    background: var(--w-primary);
    color: var(--w-on-primary);
  }
  @container (max-width: 419px) {
    p {
      flex-basis: calc(100% - 52px);
    }
    .go {
      margin-left: 52px;
    }
  }
</style>
