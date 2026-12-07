// Маршруты, у которых в виде «Кошелёк» свой экран. Образцы те же, что в Routes.svelte.
export const OWN = ['/buy', '/buy/:tariff', '/buy/:tariff/:days', '/topup', '/topup/:amount', '/pay/:id', '/promo'] as const

export type OwnPattern = (typeof OWN)[number]
