<script lang="ts">
  // alert и confirm своего дизайна в браузере: в песочнице окон браузера нет, Telegram здесь тоже нет.
  import { useT } from '../../lib/context'
  import Panel from './Panel.svelte'

  interface Props {
    kind: 'alert' | 'confirm'
    text: string
    done: (ok: boolean) => void
  }
  let { kind, text, done }: Props = $props()
  const t = useT()
</script>

<Panel label={text} onclose={() => done(false)}>
  <p class="wd-text">{text}</p>
  <div class="wd-acts">
    {#if kind === 'confirm'}<button class="btn soft" type="button" onclick={() => done(false)}>{$t('app.wd_cancel')}</button>{/if}
    <button class="btn" type="button" onclick={() => done(true)}>{$t('app.wd_ok')}</button>
  </div>
</Panel>

<style>
  .wd-text {
    margin: 0;
    font-size: 16px;
    line-height: 1.45;
    overflow-wrap: anywhere;
  }
  .wd-acts {
    display: flex;
    gap: 8px;
  }
  .wd-acts .btn {
    flex: 1;
  }
</style>
