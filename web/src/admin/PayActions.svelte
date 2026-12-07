<script lang="ts">
  import { api, errText } from './api'
  import { refundQuestion, type PayRow } from './paymentsView'
  import Icon from './ui/Icon.svelte'

  // Кнопки платежа: «Подтвердить» ручной оплаты и «Вернуть» с вопросом перед возвратом. Есть ли кнопка, решает
  // сервер флагами can_confirm и can_refund. Итог уходит наверх: экран показывает его и перечитывает список.
  let { p, ondone }: { p: PayRow; ondone: (note: string, error: string) => void } = $props()
  let asking = $state(false)
  let busy = $state(false)

  async function act(what: 'confirm' | 'refund') {
    busy = true
    try {
      await api('POST', `/payments/${p.id}/${what}`)
      asking = false
      ondone(what === 'confirm' ? 'Платёж зачислен' : 'Платёж возвращён', '')
    } catch (e) {
      ondone('', errText(e))
    } finally {
      busy = false
    }
  }
</script>

{#if asking}
  <div class="ask" role="alertdialog" aria-label="Возврат платежа">
    <p>{refundQuestion(p)}</p>
    <div class="row">
      <button type="button" class="danger" disabled={busy} onclick={() => act('refund')}>Да, вернуть</button>
      <button type="button" disabled={busy} onclick={() => (asking = false)}>Отмена</button>
    </div>
  </div>
{:else}
  <div class="row acts">
    {#if p.canConfirm}<button type="button" class="sm" disabled={busy} onclick={() => act('confirm')}><Icon name="check" size={14} />Подтвердить</button>{/if}
    {#if p.canRefund}<button type="button" class="quiet sm" disabled={busy} onclick={() => (asking = true)}>Вернуть</button>{/if}
  </div>
{/if}

<style>
  .ask {
    display: grid;
    gap: 8px;
    max-width: 360px;
    padding: 10px 12px;
    border: 1px solid color-mix(in oklab, var(--danger) 45%, var(--rule-2));
    border-radius: var(--r-s);
    background: var(--sheet);
    white-space: normal;
  }
  .ask p {
    margin: 0;
    font-size: 13px;
  }
  .acts {
    justify-content: flex-end;
    flex-wrap: nowrap;
    gap: 4px;
    margin: 0;
  }
  .sm {
    min-height: 26px;
    padding: 0 9px;
  }
</style>
