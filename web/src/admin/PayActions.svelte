<script lang="ts">
  import { api, errText } from './api'
  import { refundQuestion, type PayRow } from './paymentsView'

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
      <button class="danger" disabled={busy} onclick={() => act('refund')}>Да, вернуть</button>
      <button disabled={busy} onclick={() => (asking = false)}>Отмена</button>
    </div>
  </div>
{:else}
  <div class="row acts">
    {#if p.canConfirm}<button class="primary" disabled={busy} onclick={() => act('confirm')}>Подтвердить</button>{/if}
    {#if p.canRefund}<button class="quiet" disabled={busy} onclick={() => (asking = true)}>Вернуть</button>{/if}
  </div>
{/if}

<style>
  .ask {
    display: grid;
    gap: 8px;
    max-width: 360px;
    padding: 10px 12px;
    border: 1px solid var(--danger);
    border-radius: var(--radius-sm);
    background: var(--surface);
  }
  .ask p {
    margin: 0;
    font-size: 13px;
  }
  .acts {
    justify-content: flex-end;
    flex-wrap: nowrap;
  }
</style>
