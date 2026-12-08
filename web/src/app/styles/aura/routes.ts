// Образцы маршрутов, где у вида «Свет» свой экран. Сами экраны приходят отдельным куском сборки (screens/index.ts).
// Порядок важен: /gift/claim раньше /gift/:tariff.
export const OWN = [
  '/connect',
  '/topup',
  '/topup/:amount',
  '/pay/:id',
  '/sub',
  '/devices',
  '/ref',
  '/promo',
  '/history',
  '/more',
  '/buy',
  '/buy/:tariff',
  '/buy/:tariff/:days',
  '/trial',
  '/trial/:tariff',
  '/trial/:tariff/:days',
  '/gift/claim',
  '/gift',
  '/gift/:tariff',
  '/gift/:tariff/:days',
] as const

export type OwnPattern = (typeof OWN)[number]
