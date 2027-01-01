// Типы SDK своего дизайна Mini App Worker 1.0.0. Файл собран из исходников Worker, правки в нём не сохраняются.
// src/lib/types.gen.ts
export interface AddonsView {
    traffic: PackView[];
    device_price: number;
}
export interface AppView {
    id: string;
    name: string;
    stores: Record<string, string>;
    open_url: string;
}
export interface ConnectResponse {
    sub_url: string;
    apps: AppView[];
    other?: LinkView | null;
}
export interface ConsentView {
    status: string;
    why: string;
    tariff_id: number;
    tariff: string;
    days: number;
    amount: number;
    gateway: string;
    created_at: string;
    can_confirm: boolean;
    proposal: ProposalView | null;
}
export interface DesignView {
    source: string;
    url: string;
}
export interface DeviceView {
    hwid: string;
    platform: string;
    model: string;
    created_at: string;
    name: string;
    app: string;
    seen_days: number | null;
}
export interface DevicesResponse {
    devices: DeviceView[];
}
export interface GatewayView {
    name: string;
    title: string;
}
export interface GiftBuyResponse {
    code: string;
    link: string;
    expires_at: string;
    replayed: boolean;
}
export interface GiftCancelResponse {
    refunded: number;
}
export interface GiftClaimResponse {
    sub: SubView;
    queued: boolean;
    tariff: string;
    days: number;
}
export interface GiftView {
    id: number;
    tariff: string;
    days: number;
    price: number;
    status: string;
    created_at: string;
    expires_at: string;
}
export interface GiftsResponse {
    gifts: GiftView[];
}
export interface HistoryItem {
    amount: number;
    reason: string;
    created_at: string;
}
export interface HistoryResponse {
    items: HistoryItem[];
}
export interface LegalView {
    offer_url: string;
    privacy_url: string;
    version: string;
    accepted: boolean;
}
export interface LinkView {
    text: string;
    url: string;
}
export interface MeResponse {
    lang: string;
    username: string;
    balance: number;
    maintenance: boolean;
    features: string[];
    trial_available: boolean;
    sub: SubView | null;
    gateways: GatewayView[];
    topup_presets: number[];
    addons: AddonsView;
    bot_link: string;
    support_url?: string;
    links: LinkView[];
    email: string;
    has_telegram: boolean;
    email_on: boolean;
    notify_mail: boolean;
    telegram_name: string;
    unlink_until: string | null;
    mail_off: boolean;
    palette: PaletteView;
    fullscreen: boolean;
    style: string;
    design?: DesignView | null;
    app_name: string;
    legal?: LegalView | null;
    recurring: RecurringView;
    paid_trial: PaidTrialView | null;
}
export interface NextPlanView {
    tariff_id: number;
    tariff: string;
    days: number;
    starts_at: string;
    gift: boolean;
}
export interface PackView {
    gb: number;
    price: number;
}
export interface PaidTrialView {
    price: number;
    days: number;
    free_too: boolean;
}
export interface PaletteSideView {
    bg: string;
    surface: string;
    surface2: string;
    text: string;
    hint: string;
    line: string;
    accent: string;
    accent_text: string;
    link: string;
    danger: string;
    ok: string;
    warn: string;
}
export interface PaletteView {
    name: string;
    light: PaletteSideView;
    dark: PaletteSideView;
}
export interface PendingView {
    tariff_id: number;
    days: number;
    trial: boolean;
}
export interface PeriodView {
    days: number;
    price: number;
    per_month: number;
    saving: number;
}
export interface PromoResponse {
    kind: string;
    value: number;
}
export interface ProposalView {
    tariff_id: number;
    tariff: string;
    days: number;
    amount: number;
}
export interface QuoteResponse {
    price: number;
    balance: number;
    missing: number;
    queued: boolean;
    starts_at: string | null;
}
export interface RecurringView {
    enabled: boolean;
    gateways: string[];
    consent: ConsentView | null;
    pending: PendingView | null;
}
export interface RefResponse {
    link: string;
    invited: number;
    bought: number;
    earned: number;
    reward: string;
    days: number;
    earned_days: number;
    withdraw: RefWithdraw | null;
}
export interface RefWithdraw {
    on: boolean;
    min: number;
    available: number;
    later: number;
    later_at: string | null;
    paid: number;
    open: WithdrawView | null;
    history: WithdrawView[];
}
export interface SubView {
    state: string;
    trial: boolean;
    imported: boolean;
    tariff_id: number;
    tariff: string;
    expires_at: string;
    days_left: number;
    ending: boolean;
    grace_until: string | null;
    auto_renew: boolean;
    traffic_bytes: number;
    devices: number;
    extra_traffic_bytes: number;
    extra_devices: number;
    next: NextPlanView | null;
    renew_amount: number;
    renew_at: string | null;
    renew_autopay: boolean;
}
export interface TariffView {
    id: number;
    name: string;
    traffic_bytes: number;
    devices: number;
    periods: PeriodView[];
}
export interface TariffsResponse {
    tariffs: TariffView[];
}
export interface WithdrawView {
    id: number;
    amount: number;
    details: string;
    status: string;
    reason: string;
    created_at: string;
    decided_at: string | null;
}
// src/app/design/wire.ts
export type HapticKind = 'light' | 'success' | 'error' | 'warning';
/** Параметры методов. Метод без параметров: p нет или пустой объект. */
export interface MethodParams {
    me: void;
    /** Тарифы себе: продаваемые и тариф своей подписки, даже скрытый. gift: только продаваемые, из них выбирают подарок. */
    tariffs: {
        gift?: boolean;
    };
    quote: {
        tariff_id: number;
        days: number;
    };
    devices: void;
    connect: void;
    history: void;
    ref: void;
    gifts: void;
    trial: void;
    trialPaid: {
        tariff_id: number;
        days: number;
    };
    buy: {
        tariff_id: number;
        days: number;
    };
    topup: {
        amount: number;
        gateway?: string;
    };
    promo: {
        code: string;
    };
    autorenew: {
        on: boolean;
    };
    deviceDelete: {
        hwid: string;
    };
    deviceRename: {
        hwid: string;
        name: string;
    };
    devicesReset: void;
    giftBuy: {
        tariff_id: number;
        days: number;
    };
    giftShow: {
        id: number;
    };
    giftCancel: {
        id: number;
    };
    giftClaim: {
        code: string;
    };
    /** Заявка на вывод денег за друзей: сумма в копейках и реквизиты до 200 знаков. */
    withdraw: {
        amount: number;
        details: string;
    };
    withdrawCancel: {
        id: number;
    };
    ready: void;
    ui: {
        back?: boolean;
        swipeClose?: boolean;
        main?: {
            text: string;
            active?: boolean;
            progress?: boolean;
        } | null;
    };
    haptic: {
        kind: HapticKind;
    };
    openLink: {
        url: string;
    };
    openApp: {
        id: string;
    };
    openSupport: void;
    openBot: void;
    share: {
        kind: 'ref' | 'gift';
        id?: number;
    };
    copy: {
        text: string;
    };
    alert: {
        text: string;
    };
    confirm: {
        text: string;
    };
    close: void;
    /** Ошибка JS страницы: текст и стек. SDK шлёт её сам по window error и unhandledrejection. */
    reportError: {
        message: string;
        stack?: string;
    };
    'storage.get': {
        key: string;
    };
    'storage.set': {
        key: string;
        value: string | null;
    };
}
export type MethodName = keyof MethodParams;
/** Итог денежного действия: ответ на buy, topup, trialPaid, giftBuy и событие pay. */
export interface PayResult {
    action: 'buy' | 'topup' | 'trialPaid' | 'giftBuy';
    /** paid: деньги списаны или пришли; pending: открыта касса, итог придёт событием pay; failed: платёж не прошёл. */
    status: 'paid' | 'pending' | 'failed';
    payment_id?: number;
    /** Купленный подарок: ссылка и код для друга. */
    gift?: GiftBuyResponse;
}
/** Ответы методов. */
export interface MethodResults {
    me: MeResponse;
    tariffs: TariffsResponse;
    quote: QuoteResponse;
    devices: DevicesResponse;
    connect: ConnectResponse;
    history: HistoryResponse;
    ref: RefResponse;
    gifts: GiftsResponse;
    trial: MeResponse;
    trialPaid: PayResult;
    buy: PayResult;
    topup: PayResult;
    promo: PromoResponse;
    autorenew: MeResponse;
    deviceDelete: DevicesResponse;
    deviceRename: DevicesResponse;
    devicesReset: DevicesResponse;
    giftBuy: PayResult;
    giftShow: GiftBuyResponse;
    giftCancel: GiftCancelResponse;
    giftClaim: GiftClaimResponse;
    withdraw: RefResponse;
    withdrawCancel: RefResponse;
    ready: null;
    ui: null;
    haptic: null;
    openLink: null;
    openApp: null;
    openSupport: null;
    openBot: null;
    share: null;
    copy: boolean;
    alert: null;
    confirm: boolean;
    close: null;
    reportError: null;
    'storage.get': string | null;
    'storage.set': null;
}
export interface Insets {
    top: number;
    right: number;
    bottom: number;
    left: number;
}
export interface Viewport {
    width: number;
    height: number;
}
export type Scheme = 'light' | 'dark';
/** Первое событие по порту: всё, что дизайну нужно для первой отрисовки. */
export interface Init {
    v: number;
    /** Методы, которые есть здесь и сейчас: выключенный раздел, нет Telegram. */
    caps: MethodName[];
    /** live: абонент; preview: пример в админке; sample: SDK открыт сам по себе. */
    mode: 'live' | 'preview' | 'sample';
    platform: string;
    tg: {
        in: boolean;
        version: string;
    };
    lang: string;
    scheme: Scheme;
    palette: PaletteView;
    texts: Record<string, string>;
    insets: Insets;
    viewport: Viewport;
    me: MeResponse;
}
/** Данные событий. */
export interface EventData {
    init: Init;
    me: MeResponse;
    theme: {
        scheme: Scheme;
        palette: PaletteView;
    };
    insets: Insets;
    viewport: Viewport;
    /** Нажата «Назад» Telegram (её показывает ui({back: true})). */
    back: null;
    /** Нажата главная кнопка Telegram (ui({main})). */
    main: null;
    pay: PayResult;
    /** Экран Worker закрыл дизайн (вход, техработы, оферта, оплата) или открыл снова. */
    visible: {
        visible: boolean;
    };
    texts: {
        lang: string;
        texts: Record<string, string>;
    };
}
export type EventName = keyof EventData;
/** Ошибка ответа: код ядра или моста и текст на языке абонента. */
export interface BridgeError {
    code: string;
    text: string;
    /** Не хватает денег: цена, баланс и недостача в копейках. */
    money?: {
        price: number;
        balance: number;
        missing: number;
    };
    /** Пробному нужна подписка на канал: ссылка на канал, её можно открыть через openLink. */
    channel?: {
        url: string;
    };
}
export interface Hello {
    wd: 'hello';
    /** Версии протокола, которые знает дизайн. */
    v: number[];
    sdk?: string;
}
export interface Welcome {
    wd: 'welcome';
    v: number;
}
/** Отказ на hello: кабинет не знает ни одной версии из hello, ошибка E7006. Порта нет. */
export interface Refuse {
    wd: 'refuse';
    /** Версия протокола, которую знает кабинет. */
    v: number;
    e: BridgeError;
}
export interface Request<M extends MethodName = MethodName> {
    id: number;
    m: M;
    p?: Record<string, unknown>;
}
export type Response = {
    id: number;
    ok: true;
    r: unknown;
} | {
    id: number;
    ok: false;
    e: BridgeError;
};
export interface Event<E extends EventName = EventName> {
    ev: E;
    d: EventData[E];
}

// sdk/worker-design.ts
/** Версия SDK: уходит кабинету в hello, видна в журнале превью. */
export declare const SDK_VERSION = "1.0.0";
/** Версия протокола моста. */
export declare const PROTOCOL = 1;
/** Ошибка метода: код ядра Worker (E....) или моста (E7xxx) и текст на языке абонента, его можно показать как есть.
 * Не хватает денег: money с ценой, балансом и недостачей в копейках. Пробному нужна подписка на канал (E3011):
 * channel со ссылкой на канал. E7010: кабинет не ответил на connect. */
export declare class DesignError extends Error {
    readonly code: string;
    readonly text: string;
    readonly money?: BridgeError['money'];
    readonly channel?: BridgeError['channel'];
    constructor(e: BridgeError);
}
/** Аргументы метода: без параметров пусто, с необязательными можно не передавать. */
export type ParamsArg<M extends MethodName> = MethodParams[M] extends void ? [] : object extends MethodParams[M] ? [p?: MethodParams[M]] : [p: MethodParams[M]];
/** Метод моста как функция: wd.buy({ tariff_id, days }). storage.get и storage.set живут в wd.storage. */
export type Helpers = {
    [M in Exclude<MethodName, `${string}.${string}`>]: (...p: ParamsArg<M>) => Promise<MethodResults[M]>;
};
/** Текущее состояние: обновляется событиями раньше, чем их получат подписчики. */
export interface DesignState {
    me: MeResponse;
    scheme: Scheme;
    palette: PaletteView;
    insets: Insets;
    viewport: {
        width: number;
        height: number;
    };
    lang: string;
    texts: Record<string, string>;
    /** false: дизайн закрыт экраном Worker (вход, техработы, оферта, оплата). */
    visible: boolean;
}
export interface Design extends Helpers {
    /** live: абонент; preview: пример в админке; sample: SDK открыт сам по себе. */
    readonly mode: Init['mode'];
    readonly v: number;
    /** Методы, которые есть здесь и сейчас. Метода нет: раздел выключен владельцем или нет Telegram. */
    readonly caps: readonly MethodName[];
    readonly platform: string;
    readonly tg: Init['tg'];
    readonly state: DesignState;
    has(m: MethodName): boolean;
    call<M extends MethodName>(m: M, ...p: ParamsArg<M>): Promise<MethodResults[M]>;
    /** Подписка на событие; ответ снимает подписку. */
    on<E extends Exclude<EventName, 'init'>>(ev: E, fn: (d: EventData[E]) => void): () => void;
    /** Текст Worker по ключу с подстановками {имя}. Ключа нет: сам ключ. */
    t(key: string, vars?: Record<string, string | number>): string;
    /** Хранилище дизайна у абонента: до 50 ключей, значение до 2048 знаков, null удаляет. */
    readonly storage: {
        get(key: string): Promise<string | null>;
        set(key: string, value: string | null): Promise<null>;
    };
}
export interface ConnectOptions {
    /** Сколько ждать ответа кабинета на hello, мс. По умолчанию 10 000. Дальше connect ждёт входа абонента без предела. */
    timeoutMs?: number;
    /** Ставить ли тему на корень страницы: data-theme и переменные --wd-*. По умолчанию да. */
    theme?: boolean;
    /** Окно дизайна. По умолчанию window. */
    window?: Window;
}
/** Подключиться к кабинету. Во фрейме кабинета: канал моста; открыт сам по себе: пример. */
export declare function connect(opts?: ConnectOptions): Promise<Design>;
