package texts

import (
	"regexp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Сторож стиля: правила из openspec/review-bot.md (разделы 2 и 8), которые можно проверить по тексту.
// Нарушение чинится правкой текста. Исключение только списком styleExempt с причиной.

// adminOnly это тексты, которые видит админ, а не абонент: на них правила для абонента не действуют.
var adminOnly = map[string]bool{
	"btn.ban": true, "btn.unban": true, "btn.days7": true, "btn.open_admin": true,
	"support.card": true, "support.blocked": true, "support.too_old": true,
	// Ошибки админки и входа в неё: абонент их не видит (список из раздела 3 отчёта).
	"err.bad_markup": true, "err.bad_text": true, "err.bad_setting": true, "err.period_too_long": true,
	"err.broadcast_busy": true, "err.unreachable": true, "err.zero_amount": true, "err.need_comment": true,
	"err.already_paid": true, "err.refund_failed": true, "err.no_keys": true, "err.token_on_bot_screen": true, "err.need_app_feature": true,
	"err.need_https": true, "err.app_mode_on": true, "err.grace_no_squad": true, "err.tariff_days": true, "err.telegram_refused": true, "err.telegram_wait": true,
	"err.design_no_source": true, "err.design_own_domain": true, "err.design_sha_elsewhere": true, "err.design_too_big": true,
	"err.design_bad_zip": true, "err.design_bad_file": true, "err.design_no_index": true, "err.design_root_links": true,
	"err.bridge_preview": true, "err.campaign_code": true, "err.bad_login": true, "err.confirm_gone": true, "err.not_confirmed": true,
	"err.weak_password": true, "err.no_password": true, "err.bad_token": true, "err.owner_only": true,
	"err.confirm_pending": true, "err.bad_backup": true, "err.backup_too_big": true, "err.import_busy": true,
	"err.setup_elsewhere": true, "err.tariff_changed": true, "err.promo_changed": true,
}

// adminPrefixes это группы текстов админки. Письма (mail.*) идут своим набором: у письма другая длина.
var adminPrefixes = []string{"admin.", "topic.", "adm.", "confirm.", "chat."}

func forSubscriber(key string) bool {
	if adminOnly[key] || strings.HasPrefix(key, "mail.") {
		return false
	}
	for _, p := range adminPrefixes {
		if strings.HasPrefix(key, p) {
			return false
		}
	}
	return true
}

// styleExempt это осознанные исключения: правило → ключ → причина.
var styleExempt = map[string]map[string]string{
	"words": {
		"app.legal_privacy": "название документа «Политика обработки данных» юридическое, его задаёт владелец",
	},
	"ai": {
		// Тексты видов «Карта» и «Аура» правятся в своих ветках вместе с видами: после их правки строки убрать.
		"app.card_step_add_hint":      "текст вида «Карта», правится вместе с видом",
		"app.aura_step_add_hint":      "текст вида «Аура», правится вместе с видом",
		"app.aura_devices_empty_hint": "текст вида «Аура», правится вместе с видом",
	},
}

func exempt(rule, key string) bool {
	_, ok := styleExempt[rule][key]
	return ok
}

var (
	dashes   = "—–"
	htmlTag  = regexp.MustCompile(`</?[a-z]+>`)
	moneyAbb = regexp.MustCompile(`(?i)(^|[^\p{L}])(руб|rub)([^\p{L}]|$)|\d\s?р\.`)
)

// words режет текст на слова в нижнем регистре.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && r != '-' })
}

func hasWord(s string, set map[string]bool) string {
	for _, w := range words(s) {
		if set[strings.Trim(w, "-")] {
			return w
		}
	}
	return ""
}

func set(ws ...string) map[string]bool {
	out := map[string]bool{}
	for _, w := range ws {
		out[w] = true
	}
	return out
}

var (
	// Подстроки, которых нет ни в одном тексте, включая админку и письма.
	banned = []string{"обход", "блокировк", "censorship", "bypass", "circumvent"}
	// Слова целиком, которых нет ни в одном тексте.
	bannedWords = set("рф")
	// Извинения за наши недостатки.
	apology = []string{"извин", "к сожалению", "sorry", "unfortunately", "apolog"}
	// Обращение на «ты».
	tyForms = set("ты", "тебе", "тебя", "тобой", "твой", "твоя", "твоё", "твое", "твои", "твою", "твоего", "твоих",
		"нажми", "напиши", "выбери", "открой", "пополни", "подожди", "попробуй", "оформи", "отправь", "скопируй",
		"проверь", "включи", "добавь", "продли")
	// Язык админки и техники в текстах абонента.
	adminWordsRu = set("абонент", "абонента", "абоненту", "абонентом", "абоненте", "касса", "кассы", "кассе", "кассу",
		"кассой", "касс", "панель", "панели", "панелью", "сквад", "сквады", "сквадов", "сессия", "сессии", "сессию",
		"токен", "токена", "данные", "данных", "данными", "сервис", "сервиса")
	adminWordsEn = set("gateway", "gateways", "panel", "session", "sessions", "cabinet", "subscriber", "subscribers")
)

func TestStyleAllTexts(t *testing.T) {
	for _, d := range defs {
		if strings.TrimSpace(d.Default) == "" || strings.TrimSpace(d.En) == "" {
			t.Errorf("%s: нужны тексты Ru и En", d.Key)
		}
		for _, s := range []string{d.Default, d.En} {
			if strings.ContainsAny(s, dashes) {
				t.Errorf("%s: длинное или среднее тире в %q", d.Key, s)
			}
			low := strings.ToLower(s)
			for _, b := range banned {
				if strings.Contains(low, b) {
					t.Errorf("%s: запрещённое «%s» в %q", d.Key, b, s)
				}
			}
			if w := hasWord(s, bannedWords); w != "" {
				t.Errorf("%s: запрещённое слово «%s» в %q", d.Key, w, s)
			}
		}
	}
}

func TestStyleSubscriberTexts(t *testing.T) {
	for _, d := range defs {
		if !forSubscriber(d.Key) {
			continue
		}
		for _, s := range []string{d.Default, d.En} {
			low := strings.ToLower(s)
			for _, a := range apology {
				if strings.Contains(low, a) {
					t.Errorf("%s: извинение «%s» в %q", d.Key, a, s)
				}
			}
			if w := hasWord(s, tyForms); w != "" {
				t.Errorf("%s: обращение на «ты» («%s») в %q", d.Key, w, s)
			}
			if moneyAbb.MatchString(s) {
				t.Errorf("%s: деньги только через money(), без «руб», «р.», «RUB»: %q", d.Key, s)
			}
			if !exempt("words", d.Key) {
				if w := hasWord(s, adminWordsRu); w != "" {
					t.Errorf("%s: слово админки «%s» в %q", d.Key, w, s)
				}
				if w := hasWord(s, adminWordsEn); w != "" || strings.Contains(low, "user has") || strings.Contains(low, "this user") {
					t.Errorf("%s: слово админки в En %q", d.Key, s)
				}
			}
			checkLength(t, d.Key, s)
		}
	}
}

// visible это то, что видит абонент: без разметки и без подстановок, их длину задаёт админ или ядро.
func visible(s string) int {
	return utf8.RuneCountInString(placeholderRe.ReplaceAllString(htmlTag.ReplaceAllString(s, ""), ""))
}

func checkLength(t *testing.T, key, s string) {
	t.Helper()
	limit := 300
	switch {
	case strings.HasPrefix(key, "btn."):
		limit = 24
	case strings.HasPrefix(key, "cmd."):
		limit = 32
	case strings.HasPrefix(key, "err."):
		limit = 150
	}
	if n := visible(s); n > limit && !exempt("length", key) {
		t.Errorf("%s: %d знаков, предел %d: %q", key, n, limit, s)
	}
}

// Автосписание называется одинаково: «автопродление» (с баланса) и «автоплатёж» (с карты и звёздами).
// Третьего слова («автоподписка», «Stars subscription») нет, Ru и En говорят об одном и том же.
func TestStyleAutoChargeTerms(t *testing.T) {
	for _, d := range defs {
		ru := strings.ToLower(placeholderRe.ReplaceAllString(d.Default, ""))
		en := strings.ToLower(placeholderRe.ReplaceAllString(d.En, ""))
		for _, bad := range []string{"автоподписк", "автоплатёжем", "автоплатежем"} {
			if strings.Contains(ru, bad) {
				t.Errorf("%s: «%s», нужно «автоплатёж»: %q", d.Key, bad, d.Default)
			}
		}
		for _, bad := range []string{"auto-subscription", "stars subscription", "auto-renew ", "autorenew", "auto renewal"} {
			if strings.Contains(en, bad) {
				t.Errorf("%s: «%s», нужно autopay или auto-renewal: %q", d.Key, bad, d.En)
			}
		}
		if strings.Contains(ru, "автоплат") != strings.Contains(en, "autopay") {
			t.Errorf("%s: «автоплатёж» в Ru и autopay в En должны стоять вместе: %q / %q", d.Key, d.Default, d.En)
		}
		if strings.Contains(ru, "автопродл") != strings.Contains(en, "auto-renewal") {
			t.Errorf("%s: «автопродление» в Ru и auto-renewal в En должны стоять вместе: %q / %q", d.Key, d.Default, d.En)
		}
	}
}

// Обороты, по которым текст узнаётся как написанный по шаблону: обещания простоты вместо сути. Абоненту пишем,
// что произойдёт, а не как это легко.
var aiPhrases = []string{"одной кнопкой", "одним нажатием", "в одно нажатие", "в один клик", "в одном месте",
	"быстро и просто", "просто нажмите", "легко и", "one tap", "one click", "in one place", "quick and easy", "just tap"}

func TestStyleNoTemplatePhrases(t *testing.T) {
	for _, d := range defs {
		if !forSubscriber(d.Key) || exempt("ai", d.Key) {
			continue
		}
		for _, s := range []string{d.Default, d.En} {
			low := strings.ToLower(s)
			for _, p := range aiPhrases {
				if strings.Contains(low, p) {
					t.Errorf("%s: шаблонный оборот «%s» в %q", d.Key, p, s)
				}
			}
			if strings.Contains(s, "!") {
				t.Errorf("%s: восклицание в %q, абоненту пишем ровно", d.Key, s)
			}
		}
	}
}

// Уведомление абоненту это письмо: суть первой строкой жирным (бот делает её заголовком), ниже абзац подробностей
// (что случилось и что сделать) без пустых строк и, если нужно, после пустой строки мелкая подпись целиком курсивом.
// Ответ поддержки (notify.support_reply) пишет человек, его вид не задаётся.
func TestNoticeIsLetter(t *testing.T) {
	for _, d := range defs {
		if !strings.HasPrefix(d.Key, "notify.") || d.Key == "notify.support_reply" {
			continue
		}
		for _, s := range []string{d.Default, d.En} {
			first, rest, ok := strings.Cut(s, "\n")
			inner, bold := strings.CutPrefix(first, "<b>")
			inner, closed := strings.CutSuffix(inner, "</b>")
			body, foot, hasFoot := strings.Cut(rest, "\n\n")
			switch {
			case !ok || !bold || !closed || strings.Contains(inner, "<b>"):
				t.Errorf("%s: первая строка не жирная целиком: %q", d.Key, s)
			case strings.TrimSpace(body) == "":
				t.Errorf("%s: под сутью нужен абзац подробностей: %q", d.Key, s)
			case hasFoot && !(strings.HasPrefix(foot, "<i>") && strings.HasSuffix(foot, "</i>") && !strings.Contains(foot, "\n")):
				t.Errorf("%s: после пустой строки только подпись целиком курсивом: %q", d.Key, s)
			}
		}
	}
}
