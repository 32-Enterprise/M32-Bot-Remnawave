// Образцы маршрутов, где у вида «Свет» свой экран. Сами экраны приходят отдельным куском сборки (screens/index.ts).
export const OWN = [
  '/topup',
  '/topup/:amount',
  '/pay/:id',
  '/promo',
  '/buy',
  '/buy/:tariff',
  '/buy/:tariff/:days',
  '/trial',
  '/trial/:tariff',
  '/trial/:tariff/:days',
] as const

export type OwnPattern = (typeof OWN)[number]
