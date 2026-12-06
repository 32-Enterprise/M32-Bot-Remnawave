package core

import (
	"strconv"
	"strings"
)

// BotModeApp это режим бота Mini App в bot.mode.
const BotModeApp = "app"

// AppMode говорит, в режиме ли Mini App бот: тогда экраны меню заменяет экран «Открыть приложение».
func (c *Core) AppMode() bool { return c.cfg.String("bot.mode") == BotModeApp }

// checkBotMode не даёт поставить режим Mini App, который абонент не откроет: раздел Mini App выключен или адрес
// сервиса не на https (Telegram открывает web_app только по https). И не даёт выключить раздел, пока режим app.
func (c *Core) checkBotMode(p settingPayload) error {
	switch {
	case p.Key == "bot.mode" && !p.Reset && p.Value == BotModeApp:
		if !c.Feature(FeatureApp) {
			return ErrNeedAppFeature
		}
		if !strings.HasPrefix(c.pubURL, "https://") {
			return ErrNeedHTTPS
		}
	case p.Key == FeatureSetting(FeatureApp) && !p.Reset && c.AppMode():
		if on, _ := strconv.ParseBool(p.Value); !on {
			return ErrAppModeOn
		}
	}
	return nil
}
