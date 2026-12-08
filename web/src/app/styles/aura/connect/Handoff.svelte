<script lang="ts">
  // Передача подписки: знак сервиса, по пунктиру бежит свет к плитке приложения. Только украшение.
  import Logo from '../../../ui/Logo.svelte'
  import { initial } from '../view'

  interface Props {
    app: string
    name: string
  }
  let { app, name }: Props = $props()
</script>

<div class="handoff" aria-hidden="true">
  <span class="end"><Logo size={44} />{name}</span>
  <span class="beam"><i></i></span>
  <span class="end"><span class="tile">{initial(app)}</span>{app}</span>
</div>

<style>
  .handoff {
    display: flex;
    align-items: center;
    margin: 16px 0 0;
    padding: 16px 12px;
    border-radius: var(--au-r-ctl);
    background: radial-gradient(60% 120% at 50% 50%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 70%), var(--bg);
    box-shadow: inset 0 0 0 1px var(--au-hair);
  }
  .end {
    width: 72px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    overflow: hidden;
    color: var(--hint);
    font-size: 12px;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .tile {
    width: 44px;
    height: 44px;
    display: grid;
    place-items: center;
    border-radius: 13px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--au-hair), 0 4px 12px -6px color-mix(in srgb, black 30%, transparent);
    color: var(--text);
    font-size: 21px;
    font-weight: 650;
  }
  .beam {
    position: relative;
    flex: 1;
    height: 2px;
    margin-bottom: 18px;
    background: repeating-linear-gradient(90deg, color-mix(in srgb, var(--hint) 45%, transparent) 0 4px, transparent 4px 9px);
  }
  .beam i {
    position: absolute;
    top: -3px;
    left: 0;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--accent);
    box-shadow: 0 0 10px 2px color-mix(in srgb, var(--accent) 60%, transparent);
    animation: travel 2.2s var(--au-ease) infinite;
  }
  @keyframes travel {
    from {
      left: 0;
      opacity: 0;
    }
    15% {
      opacity: 1;
    }
    85% {
      opacity: 1;
    }
    to {
      left: calc(100% - 8px);
      opacity: 0;
    }
  }
</style>
