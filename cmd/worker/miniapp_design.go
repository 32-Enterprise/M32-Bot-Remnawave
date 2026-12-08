package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/web"
)

// withDesign отдаёт архивы своего дизайна (/design/) и его SDK (/design-sdk/) раньше остальных адресов.
func withDesign(c *core.Core, publicURL string, next http.Handler, log *slog.Logger) http.Handler {
	files := func(ctx context.Context, sha, name string) (web.DesignFile, bool) {
		a, err := c.DesignFiles(ctx, sha)
		if err != nil {
			if !errors.Is(err, core.ErrNotFound) {
				log.Warn("архив своего дизайна не прочитан", "sha", sha, "err", err)
			}
			return web.DesignFile{}, false
		}
		f, ok := a.Files[name]
		return web.DesignFile{Data: f.Data, Type: f.Type}, ok
	}
	return web.WithDesign(files, siteOrigin(publicURL), next)
}

// siteOrigin это источник сервиса https://<домен> из PUBLIC_URL: строчными и без пути, как его сравнивает CSP.
func siteOrigin(publicURL string) string {
	u, err := url.Parse(publicURL)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(u.Host)
}
