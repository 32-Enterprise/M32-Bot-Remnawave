// Код создан командой make types из структур Go (пакет api). Руками не править.

export interface AddonsView {
  traffic: PackView[];
  device_price: number;
}

export interface AdminAppIcon {
  custom: boolean;
  updated_at: string | null;
  url: string;
}

export interface AdminAppIconSet {
  png_base64: string;
}

export interface AdminAttention {
  items: AdminSignal[];
}

export interface AdminAudit {
  id: number;
  admin_tg: number;
  action: string;
  target: string;
  details: Record<string, string>;
  ip: string;
  at: string;
}

export interface AdminAuditList {
  items: AdminAudit[];
  next: number;
  actions: string[];
}

export interface AdminBalance {
  balance: number;
}

export interface AdminBotImportReport {
  source: string;
  created: number;
  filled: number;
  kept: number;
  balances: number;
  balance_sum: number;
  subs: number;
  referrals: number;
  promos: number;
  promos_off: number;
  promo_uses: number;
  bans: number;
  reasons: AdminImportReason[];
  skipped: AdminBotSkip[];
  warnings: AdminBotWarning[];
  warning_count: number;
}

export interface AdminBotPhotoSet {
  data_base64: string;
}

export interface AdminBotProfile {
  langs: AdminBotProfileLang[];
  limits: AdminBotProfileLimits;
  photo_max_bytes: number;
  changed: number;
}

export interface AdminBotProfileLang {
  lang: string;
  name: string;
  short_description: string;
  description: string;
}

export interface AdminBotProfileLimits {
  name: number;
  short_description: number;
  description: number;
}

export interface AdminBotProfileSet {
  langs: AdminBotProfileLang[];
}

export interface AdminBotSkip {
  ref: number;
  promo: boolean;
  reason: string;
}

export interface AdminBotWarning {
  table: string;
  ref: number;
  reason: string;
}

export interface AdminBroadcast {
  id: number;
  segment: string;
  text: string;
  button_text: string;
  button_url: string;
  status: string;
  total: number;
  sent: number;
  failed: number;
  blocked: number;
  created_at: string;
  started_at: string | null;
  done_at: string | null;
}

export interface AdminBroadcastList {
  items: AdminBroadcast[];
  next: number;
}

export interface AdminCampaign {
  id: number;
  code: string;
  name: string;
  partner_percent: number;
  active: boolean;
  created_at: string;
  link: string;
}

export interface AdminCampaignList {
  items: AdminCampaign[];
}

export interface AdminCampaignReport {
  campaign: AdminCampaign;
  from: string;
  to: string;
  hits: number;
  new_users: number;
  trials: number;
  payments: number;
  revenue: number;
  partner_share: number;
}

export interface AdminChatCode {
  code: string;
  link: string;
}

export interface AdminCheckPart {
  key: string;
  ok: boolean;
  reason: string;
}

export interface AdminChoice {
  value: string;
  label: string;
}

export interface AdminConfirm {
  id: number;
  kind: string;
  status: string;
  created_at: string;
  expires_at: string;
  answered_at: string | null;
  error?: ErrorBody | null;
}

export interface AdminConfirmList {
  items: AdminConfirm[];
}

export interface AdminConsent {
  id: number;
  status: string;
  why: string;
  gateway: string;
  tariff_id: number;
  days: number;
  amount: number;
  terms: string;
  fails: number;
  created_at: string;
  revoked_at: string | null;
}

export interface AdminDay {
  day: string;
  gross: number;
  refunded: number;
  revenue: number;
}

export interface AdminDesign {
  screens: AdminDesignScreen[];
  previews: string[];
  buttons: AdminDesignButton[];
  items: AdminDesignItem[];
  limits: AdminDesignLimits;
  features: AdminDesignFeature[];
  looks: string;
  menu: string;
  custom: string;
  legacy: boolean;
  default_menu: string[][];
}

export interface AdminDesignActivate {
  sha: string;
}

export interface AdminDesignArchive {
  sha: string;
  size: number;
  files: number;
  unpacked: number;
  by_tg: number;
  created_at: string;
  active: boolean;
  url: string;
}

export interface AdminDesignArchives {
  items: AdminDesignArchive[];
  limits: AdminDesignZipLimits;
}

export interface AdminDesignButton {
  key: string;
  text: string;
  no_hide: boolean;
  no_icon: boolean;
}

export interface AdminDesignDraft {
  buttons: string | null;
  menu: string | null;
  custom: string | null;
  features: Record<string, boolean>;
}

export interface AdminDesignFeature {
  name: string;
  key: string;
  on: boolean;
}

export interface AdminDesignItem {
  id: string;
  text: string;
}

export interface AdminDesignLimits {
  menu_rows: number;
  menu_in_row: number;
  custom: number;
  custom_text: number;
  page_title: number;
  page_body: number;
  custom_url: number;
  photo_bytes: number;
}

export interface AdminDesignPhotoSet {
  screen: string;
  data_base64: string;
}

export interface AdminDesignPreview {
  blocks: unknown[];
  rows: AdminPreviewButton[][];
  photo: string;
  problems: AdminSettingProblem[];
}

export interface AdminDesignPreviewReq {
  screen: string;
  draft: AdminDesignDraft;
}

export interface AdminDesignScreen {
  key: string;
  photo: AdminScreenPhoto | null;
}

export interface AdminDesignScreenReq {
  screen: string;
}

export interface AdminDesignZipLimits {
  zip: number;
  unpacked: number;
  files: number;
}

export interface AdminDevice {
  hwid: string;
  platform: string;
  model: string;
}

export interface AdminExpires {
  expires_at: string;
}

export interface AdminFigures {
  revenue: number;
  active_subs: number;
  new_users: number;
  trials: number;
  trials_paid: number;
  trial_pct: number | null;
  payments: number;
  avg_check: number;
}

export interface AdminGateLink {
  url: string;
  on: boolean;
}

export interface AdminGateway {
  name: string;
  title: string;
  enabled: boolean;
  configured: boolean;
  sort: number;
  last_paid_at: string | null;
  pending: number;
  settings: AdminSetting[];
}

export interface AdminGatewayList {
  items: AdminGateway[];
}

export interface AdminGatewayName {
  name: string;
  title: string;
}

export interface AdminGatewayRevenue {
  gateway: string;
  title: string;
  revenue: number;
}

export interface AdminGatewaysOn {
  on: number;
  all: number;
}

export interface AdminGroup {
  id: number;
  title: string;
  forum: boolean;
  reachable: boolean;
  bound_at: string;
  rights: AdminGroupRights;
}

export interface AdminGroupRights {
  status: string;
  manage_topics: boolean;
  delete_messages: boolean;
  pin_messages: boolean;
}

export interface AdminImportReason {
  reason: string;
  count: number;
}

export interface AdminImportReport {
  subs: number;
  new_users: number;
  reasons: AdminImportReason[];
  skipped: AdminImportSkip[];
}

export interface AdminImportSkip {
  username: string;
  reason: string;
}

export interface AdminLedger {
  amount: number;
  reason: string;
  comment: string;
  admin_tg: number;
  created_at: string;
}

export interface AdminLoginStarted {
  id: string;
  code: string;
}

export interface AdminLoginState {
  status: string;
}

export interface AdminMaintenance {
  on: boolean;
  text: string;
  pending?: boolean;
  confirm_id?: number;
  expires_at?: string | null;
}

export interface AdminMe {
  tg_id: number;
  owner: boolean;
  perms: string[];
  palette: PaletteView;
  name: string;
  bot: string;
  name_fallback: string;
  icon: string;
}

export interface AdminMember {
  tg_id: number;
  owner: boolean;
  perms: string[];
  disabled: boolean;
}

export interface AdminMenu {
  pending_payments: number | null;
  gateways: AdminGatewaysOn | null;
  active_subs: number | null;
  broadcast_running: boolean | null;
  miniapp: boolean | null;
  maintenance: boolean | null;
  open_withdrawals: number | null;
  setup_left: number | null;
}

export interface AdminNotify {
  bound: boolean;
  group: AdminGroup | null;
  topics: AdminTopic[];
}

export interface AdminOverview {
  period: string;
  from: string;
  to: string;
  prev_from: string;
  prev_to: string;
  days: number[];
  prev_days: number[];
  hours: number[];
  prev_hours: number[];
  gateways: AdminGatewayRevenue[];
  now: AdminFigures;
  prev: AdminFigures;
  revenue_pct: number | null;
  active_subs_pct: number | null;
  new_users_pct: number | null;
  avg_check_pct: number | null;
  trial_delta: number | null;
}

export interface AdminOwnLimits {
  username: string;
  traffic_bytes: number;
  devices: number;
  reset: string;
}

export interface AdminPalette {
  name: string;
  accent: string;
  current: PaletteView;
  sets: PaletteView[];
}

export interface AdminPalettePreview {
  palette: PaletteView | null;
  problems: AdminSettingProblem[];
}

export interface AdminPaletteReq {
  palette: string;
  accent: string;
}

export interface AdminPayPeriod {
  created: number;
  paid: number;
  rate_pct: number | null;
  failed: number;
  pending: number;
  refunds: number;
  refund_sum: number;
}

export interface AdminPayStats {
  now: AdminPayPeriod;
  prev: AdminPayPeriod;
  prev_from: string;
  rate_delta: number | null;
}

export interface AdminPayTotal {
  count: number;
  amount: number;
}

export interface AdminPayment {
  id: number;
  user_id: number;
  username: string;
  gateway: string;
  amount: number;
  status: string;
  created_at: string;
  paid_at: string | null;
  gateway_title: string;
  can_confirm: boolean;
  can_refund: boolean;
  at: string;
  day: string;
  part_refunded: number;
  part_refunded_at: string | null;
}

export interface AdminPaymentList {
  items: AdminPayment[];
  next: number;
  next_at: string;
  gateways: AdminGatewayName[];
  total: AdminPayTotal;
  today: string;
}

export interface AdminPeriod {
  days: number;
  price: number;
}

export interface AdminPreviewButton {
  text: string;
  style: string;
  icon: string;
  action: string;
  url: string;
}

export interface AdminPromo {
  id: number;
  version: string;
  code: string;
  kind: string;
  value: number;
  tariff_id: number;
  max_uses: number;
  uses: number;
  new_only: boolean;
  expires_at: string | null;
  until: string;
  active: boolean;
  link: string;
}

export interface AdminPromoList {
  items: AdminPromo[];
  next: number;
}

export interface AdminReadKey {
  id: number;
  name: string;
  ip: string;
  created_at: string;
  seen_at: string | null;
  disabled: boolean;
}

export interface AdminReadKeyList {
  items: AdminReadKey[];
}

export interface AdminReadKeyNew {
  pending: boolean;
  confirm_id: number;
  expires_at: string | null;
  token: string;
}

export interface AdminRefLeader {
  user_id: number;
  tg_id: number;
  username: string;
  email: string;
  invited: number;
  bought: number;
  earned: number;
  days: number;
}

export interface AdminRefLeaders {
  items: AdminRefLeader[];
}

export interface AdminScreenPhoto {
  mime: string;
  size: number;
  updated_at: string;
}

export interface AdminScreenPhotoFile {
  mime: string;
  data_base64: string;
}

export interface AdminSearch {
  users?: AdminUserRow[];
  payments?: AdminPayment[];
  promos?: AdminPromo[];
  campaigns?: AdminCampaign[];
}

export interface AdminSegmentCount {
  count: number;
}

export interface AdminSession {
  id: string;
  admin_tg: number;
  ip: string;
  agent: string;
  created_at: string;
  seen_at: string;
  current: boolean;
}

export interface AdminSessionList {
  items: AdminSession[];
}

export interface AdminSetting {
  key: string;
  kind: string;
  group: string;
  desc: string;
  default: string;
  value: string;
  changed: boolean;
  secret: boolean;
  confirm: boolean;
  restart: boolean;
  screen: string;
  choices?: AdminChoice[];
  when?: string;
  forced?: string;
}

export interface AdminSettingList {
  items: AdminSetting[];
}

export interface AdminSettingProblem {
  key: string;
  code: string;
  text: string;
}

export interface AdminSettingResult {
  pending: boolean;
  confirm_id: number;
  expires_at: string | null;
}

export interface AdminSettingValue {
  key: string;
  value: string;
}

export interface AdminSettingsSetMany {
  items: AdminSettingValue[];
}

export interface AdminSetup {
  steps: AdminSetupStep[];
  left: number;
  shown: boolean;
}

export interface AdminSetupCheck {
  ok: boolean;
  parts: AdminCheckPart[];
  setup: AdminSetup;
}

export interface AdminSetupStep {
  key: string;
  done: boolean;
  screen: string;
  target: string;
}

export interface AdminSignal {
  kind: string;
  screen: string;
  target: string;
  title: string;
  count: number;
  amount: number;
  since: string | null;
  users: number[];
}

export interface AdminSquad {
  uuid: string;
  name: string;
  members: number;
}

export interface AdminStats {
  from: string;
  to: string;
  days: AdminDay[];
  gateways: AdminGatewayRevenue[];
  revenue: number;
  new_users: number;
  trials: number;
  first_paid: number;
  active_subs: number;
  stuck_tasks: number;
  stuck_users: number[];
  pay: AdminPayStats;
}

export interface AdminSub {
  tariff: string;
  trial: boolean;
  status: string;
  period_days: number;
  price: number;
  expires_at: string;
  grace_until: string | null;
  auto_renew: boolean;
  traffic_bytes: number;
  device_limit: number;
  next_tariff: string;
  next_days: number;
  next_price: number;
  extra_traffic_bytes: number;
  extra_traffic_until: string | null;
  extra_devices: number;
  imported: boolean;
  own: AdminOwnLimits | null;
}

export interface AdminTariff {
  id: number;
  version: string;
  name: string;
  traffic_bytes: number;
  devices: number;
  reset: string;
  squads: string[];
  active: boolean;
  sort: number;
  periods: AdminPeriod[];
  pending?: boolean;
  confirm_id?: number;
  expires_at?: string | null;
}

export interface AdminTariffList {
  tariffs: AdminTariff[];
  squads: AdminSquad[];
  squads_ok: boolean;
}

export interface AdminTeam {
  items: AdminMember[];
}

export interface AdminText {
  key: string;
  params: string[];
  default_ru: string;
  default_en: string;
  ru: string;
  en: string;
  changed_ru: boolean;
  changed_en: boolean;
}

export interface AdminTextList {
  items: AdminText[];
}

export interface AdminTopic {
  id: string;
  title: string;
  enabled: boolean;
  locked: boolean;
  thread: number;
}

export interface AdminTopicCheck {
  topic: string;
  delivered: boolean;
}

export interface AdminTopicCheckReq {
  topic: string;
}

export interface AdminUserCard {
  id: number;
  tg_id: number;
  username: string;
  email: string;
  mail_off: boolean;
  notify_mail: boolean;
  lang: string;
  balance: number;
  banned: boolean;
  unreachable: boolean;
  created_at: string;
  referrer_tg: number;
  sub: AdminSub | null;
  ledger: AdminLedger[];
  payments: AdminPayment[];
  audit: AdminAudit[];
  devices: AdminDevice[];
  devices_ok: boolean;
  consents: AdminConsent[];
}

export interface AdminUserList {
  items: AdminUserRow[];
  next: number;
}

export interface AdminUserRow {
  id: number;
  tg_id: number;
  username: string;
  email: string;
  status: string;
  banned: boolean;
  balance: number;
  expires_at: string | null;
  created_at: string;
}

export interface AdminWithdrawReject {
  reason: string;
}

export interface AdminWithdrawal {
  id: number;
  user_id: number;
  tg_id: number;
  username: string;
  email: string;
  amount: number;
  details: string;
  status: string;
  reason: string;
  admin_tg: number;
  created_at: string;
  taken_at: string | null;
  decided_at: string | null;
}

export interface AdminWithdrawalCard {
  item: AdminWithdrawal;
  earned: number;
  paid: number;
  pending: number;
  available: number;
  balance: number;
  later: number;
  later_at: string | null;
}

export interface AdminWithdrawalList {
  items: AdminWithdrawal[];
  next: number;
}

export interface AppView {
  id: string;
  name: string;
  stores: Record<string, string>;
  open_url: string;
}

export interface BuyResponse {
  sub: SubView;
  queued: boolean;
}

export interface ChannelDetails {
  url: string;
}

export interface ConfirmRequest {
  tariff_id: number;
  amount: number;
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

export interface DesignLogRequest {
  reason: string;
  message?: string;
}

export interface DesignView {
  source: string;
  url: string;
}

export interface DeviceNameRequest {
  name: string;
}

export interface DeviceRequest {
  price: number;
  key: string;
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

export interface ErrorBody {
  code: string;
  text: string;
  detail?: string;
  money?: MoneyDetails | null;
  limit?: LimitDetails | null;
  channel?: ChannelDetails | null;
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

export interface LimitDetails {
  min: number;
  max: number;
}

export interface LinkTgResponse {
  link: string;
  expires_at: string;
}

export interface LinkView {
  text: string;
  url: string;
}

export interface LoginMethodsResponse {
  email: boolean;
}

export interface LoginPollResponse {
  state: string;
}

export interface LoginStartResponse {
  id: string;
  code: string;
  link: string;
  expires_at: string;
  expires_in: number;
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

export interface MoneyDetails {
  price: number;
  balance: number;
  missing: number;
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

export interface PaymentResponse {
  id: number;
  gateway: string;
  amount: number;
  status: string;
  created_at: string;
  paid_at: string | null;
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

export interface SessionResponse {
  token: string;
  lang: string;
  expires_at: string;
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

export interface TermsResponse {
  text: string;
  amount: number;
}

export interface TextsResponse {
  lang: string;
  texts: Record<string, string>;
}

export interface TopupResponse {
  payment_id: number;
  gateway: string;
  url: string;
  invoice_link: string;
  details: string;
  ext_amount: number;
  ext_currency: string;
}

export interface TrafficRequest {
  gb: number;
  price: number;
  key: string;
}

export interface WithdrawCancelRequest {
  id: number;
}

export interface WithdrawRequest {
  amount: number;
  details: string;
  key: string;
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
