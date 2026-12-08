package core

import (
	"context"
	"slices"
	"sync"
)

// designCacheMax это предел распакованных архивов в памяти: три архива наибольшего размера.
const designCacheMax = 3 * DesignMaxUnpacked

// designCache держит распакованные архивы по sha. Когда сумма больше предела, уходит самый давний по распаковке.
// Один архив распаковывается один раз, даже если сотня абонентов открыла его разом после смены дизайна.
type designCache struct {
	mu    sync.Mutex
	items map[string]*designEntry
	order []string // распакованные, от давнего к новому
	bytes int64
}

type designEntry struct {
	done chan struct{} // закрыт, когда распаковка кончилась
	a    *DesignArchive
	err  error
}

// DesignFiles отдаёт распакованный архив дизайна по sha для раздачи с /design/<sha>/. Отдаёт любой загруженный
// архив, не только активный: превью в админке показывает ещё не включённый. Нет архива или sha не той формы:
// ErrNotFound. Файлы архива общие для всех вызовов, менять их нельзя.
func (c *Core) DesignFiles(ctx context.Context, sha string) (*DesignArchive, error) {
	if !designSHARe.MatchString(sha) {
		return nil, ErrNotFound
	}
	// Распаковку не обрывает уход первого абонента: её ждут и другие.
	ctx = context.WithoutCancel(ctx)
	return c.designFiles.get(sha, func() (*DesignArchive, error) {
		data, err := c.store.DesignData(ctx, sha)
		if err != nil {
			return nil, err
		}
		return checkDesignArchive(data) // архив проверен при загрузке: ошибка тут только от испорченной базы
	})
}

func (dc *designCache) get(sha string, load func() (*DesignArchive, error)) (*DesignArchive, error) {
	dc.mu.Lock()
	e, ok := dc.items[sha]
	if ok {
		dc.mu.Unlock()
		<-e.done
		return e.a, e.err
	}
	if dc.items == nil {
		dc.items = map[string]*designEntry{}
	}
	e = &designEntry{done: make(chan struct{})}
	dc.items[sha] = e
	dc.mu.Unlock()

	e.a, e.err = load()
	close(e.done)

	dc.mu.Lock()
	defer dc.mu.Unlock()
	if e.err != nil {
		delete(dc.items, sha) // ошибку не помним: незнакомые sha не копятся в памяти
		return e.a, e.err
	}
	dc.order = append(dc.order, sha)
	dc.bytes += e.a.Bytes
	for dc.bytes > designCacheMax && len(dc.order) > 1 {
		old := dc.order[0]
		dc.bytes -= dc.items[old].a.Bytes
		delete(dc.items, old)
		dc.order = slices.Delete(dc.order, 0, 1)
	}
	return e.a, nil
}
