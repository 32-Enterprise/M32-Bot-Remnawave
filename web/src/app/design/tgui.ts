// Кнопки Telegram в режиме своего дизайна: «Назад», главная кнопка и свайп закрытия. Дизайн просит их через
// ui({back, main, swipeClose}), нажатия получает событиями back и main. Пока дизайн закрыт экраном Worker
// (оплата, получение подарка), «Назад» ведёт этот экран, главной кнопки нет, свайп выключен.
import type { TgWebApp } from '../../lib/telegram'
import type { MethodParams } from './protocol'

type Ui = MethodParams['ui']

export interface TelegramUi {
  /** Запрос дизайна: поля, которых нет, остаются как были. */
  set(p: Ui): void
  /** Экран Worker поверх дизайна; back: куда ведёт «Назад» этого экрана, null: кнопки нет. */
  cover(covered: boolean, back: (() => void) | null): void
  stop(): void
}

export function telegramUi(tg: TgWebApp | null, emit: (ev: 'back' | 'main') => void): TelegramUi {
  let want: Required<Pick<Ui, 'back' | 'swipeClose'>> & { main: Ui['main'] } = { back: false, swipeClose: false, main: null }
  let covered = false
  let coverBack: (() => void) | null = null
  const onBack = () => (covered ? coverBack?.() : emit('back'))
  const onMain = () => {
    if (!covered) emit('main')
  }

  function apply() {
    if (!tg) return
    const back = covered ? !!coverBack : want.back
    if (back) tg.BackButton.show()
    else tg.BackButton.hide()
    if (!covered && want.swipeClose) tg.enableVerticalSwipes?.()
    else tg.disableVerticalSwipes?.()
    const mb = tg.MainButton
    if (!mb) return
    const main = covered ? null : want.main
    if (!main) return mb.hide()
    mb.setText(main.text)
    if (main.active === false) mb.disable()
    else mb.enable()
    if (main.progress) mb.showProgress(false)
    else mb.hideProgress()
    mb.show()
  }

  if (tg) {
    tg.BackButton.onClick(onBack)
    tg.MainButton?.onClick(onMain)
    apply()
  }

  return {
    set(p) {
      want = {
        back: p.back ?? want.back,
        swipeClose: p.swipeClose ?? want.swipeClose,
        main: p.main === undefined ? want.main : p.main,
      }
      apply()
    },
    cover(c, back) {
      covered = c
      coverBack = back
      apply()
    },
    stop() {
      if (!tg) return
      tg.BackButton.offClick(onBack)
      tg.BackButton.hide()
      tg.MainButton?.offClick(onMain)
      tg.MainButton?.hide()
    },
  }
}
