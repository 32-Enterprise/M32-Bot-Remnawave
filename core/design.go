package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"time"
)

var designSHARe = regexp.MustCompile(`^[0-9a-f]{64}$`)

// UploadDesign проверяет и сохраняет архив своего дизайна. Только владелец. Архив разбирается после проверки права
// и до транзакции: распаковка не держит запись в базу. Такой же архив уже есть: строка прежняя, журнал пишет
// повтор. Абоненты архив не видят, пока его не включит ActivateDesign.
func (c *Core) UploadDesign(ctx context.Context, actor Actor, data []byte) (Design, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "design.upload"); err != nil {
		return Design{}, err
	}
	a, err := checkDesignArchive(data)
	if err != nil {
		return Design{}, err
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	err = c.ownerAction(ctx, actor, "design.upload", func(tx Tx, now time.Time, res *ownerResult) error {
		res.Target = "design:" + sha
		res.Details = map[string]string{"bytes": itoa(int64(len(data))), "files": itoa(int64(len(a.Files)))}
		return tx.SaveDesign(Design{SHA: sha, Data: data, Size: len(data), Files: len(a.Files), Unpacked: a.Bytes,
			ByTg: actor.tg, CreatedAt: now})
	})
	if err != nil {
		return Design{}, err
	}
	list, err := c.designs(ctx)
	if err != nil {
		return Design{}, err
	}
	i := slices.IndexFunc(list, func(d Design) bool { return d.SHA == sha })
	if i < 0 {
		return Design{}, ErrInternal // архив только что записан: сюда приводит только сбой базы
	}
	return list[i], nil
}

// Designs отдаёт загруженные архивы без файлов, новые первыми, с отметкой активного. Только владелец.
func (c *Core) Designs(ctx context.Context, actor Actor) ([]Design, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "design.list"); err != nil {
		return nil, err
	}
	return c.designs(ctx)
}

func (c *Core) designs(ctx context.Context) ([]Design, error) {
	list, err := c.store.Designs(ctx)
	if err != nil {
		return nil, err
	}
	active := c.cfg.String("app.design_sha")
	for i := range list {
		list[i].Active = list[i].SHA == active
	}
	return list, nil
}

// ActivateDesign делает загруженный архив активным: app.design_sha и источник archive одной записью с журналом.
// Только владелец. Вид кабинета не меняется, «Свой» включает app.style. Абоненты видят архив при следующем
// открытии; откат на прошлый архив это тот же вызов с его sha.
func (c *Core) ActivateDesign(ctx context.Context, actor Actor, sha string) error {
	cfg, err := c.configAdmin()
	if err != nil {
		return err
	}
	return c.ownerAction(ctx, actor, "design.activate", func(tx Tx, now time.Time, res *ownerResult) error {
		if !designSHARe.MatchString(sha) {
			return ErrNotFound
		}
		switch ok, err := tx.HasDesign(sha); {
		case err != nil:
			return err
		case !ok:
			return ErrNotFound
		}
		old, _ := cfg.Current("app.design_sha")
		res.Target, res.Details = "design:"+sha, map[string]string{"old": old}
		for _, kv := range [][2]string{{"app.design_sha", sha}, {"app.design_source", "archive"}} {
			ch, err := cfg.PrepareSet(kv[0], kv[1])
			if err != nil {
				return settingErr(err)
			}
			if err := c.writeChange(tx, cfg, ch, now, res); err != nil {
				return err
			}
		}
		return nil
	})
}
