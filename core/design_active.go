package core

// DesignChoice это свой дизайн, который кабинет показывает абоненту. URL это адрес страницы для фрейма: у архива
// путь /design/<sha>/index.html на домене бота, у своего хостинга адрес из app.design_url.
type DesignChoice struct {
	Source string // archive или url
	URL    string
}

// DesignPage это адрес страницы архива дизайна на домене бота.
func DesignPage(sha string) string { return "/design/" + sha + "/index.html" }

// ActiveDesign отдаёт свой дизайн, если вид «Свой» и у него есть источник. Иначе false: кабинет рисует встроенный вид.
func (c *Core) ActiveDesign() (DesignChoice, bool) {
	if c.cfg.String("app.style") != styleCustom || !designReady(c.cfg) {
		return DesignChoice{}, false
	}
	if c.cfg.String("app.design_source") == "url" {
		return DesignChoice{Source: "url", URL: c.cfg.String("app.design_url")}, true
	}
	return DesignChoice{Source: "archive", URL: DesignPage(c.cfg.String("app.design_sha"))}, true
}
