package core

import (
	"strconv"
	"strings"
)

// BotModeApp это режим бота Mini App в bot.mode.
const BotModeApp = "app"

// AppMode говорит, в режиме ли Mini App бот: тогда экраны меню заменяет экран «Открыть приложение».
func (c *Core) AppMode() bool { return c.cfg.String("bot.mode") == BotModeApp }

// MenuButtonApp говорит, открывает ли кнопка меню бота Mini App: её включил владелец (app.miniapp) или бот в режиме
// Mini App, и раздел Mini App включён. Иначе кнопка меню показывает список команд. Бот ставит кнопку Mini App, только
// если ещё и адрес Mini App годится для Telegram.
func (c *Core) MenuButtonApp() bool {
	return (c.cfg.Bool("app.miniapp") || c.AppMode()) && c.Feature(FeatureApp)
}

// forcedSetting это значение, которое действует у настройки вместо записанного, или пусто, если действует записанное.
// В режиме Mini App кнопка меню всегда открывает Mini App, что бы ни стояло в app.miniapp: админка показывает это
// и не даёт выключить кнопку, которая не выключится.
func (c *Core) forcedSetting(key string) string {
	if key == "app.miniapp" && c.AppMode() {
		return "true"
	}
	return ""
}

// checkBotMode не даёт поставить режим Mini App, который абонент не откроет: раздел Mini App выключен или адрес
// сервиса не на https (Telegram открывает web_app только по https). И не даёт выключить раздел, пока режим app.
// Прочие настройки читаются из cfg: при правке нескольких сразу это настройки, какими они станут.
func (c *Core) checkBotMode(p settingPayload, cfg Config) error {
	switch {
	case p.Key == "bot.mode" && !p.Reset && p.Value == BotModeApp:
		if !cfg.Bool("feature.app") {
			return ErrNeedAppFeature
		}
		if !strings.HasPrefix(c.pubURL, "https://") {
			return ErrNeedHTTPS
		}
	case p.Key == FeatureSetting(FeatureApp) && !p.Reset && cfg.String("bot.mode") == BotModeApp:
		if on, _ := strconv.ParseBool(p.Value); !on {
			return ErrAppModeOn
		}
	}
	return nil
}
