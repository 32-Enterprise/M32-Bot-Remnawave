package core

import (
	"context"
	"time"
)

// Design это загруженный архив своего дизайна. Data есть только у чтения одного архива, список отдаёт без него.
type Design struct {
	SHA       string // sha256 архива в hex: адрес /design/<sha>/
	Data      []byte // архив zip как загружен
	Size      int    // байт архива
	Files     int    // файлов после проверки
	Unpacked  int64  // байт распакованного
	ByTg      int64  // кто загрузил
	CreatedAt time.Time
	Active    bool // это app.design_sha; хранилище его не знает, ставит ядро
}

// DesignStore это чтение архивов дизайна с читающего соединения.
type DesignStore interface {
	// Designs отдаёт архивы без файлов, новые первыми.
	Designs(ctx context.Context) ([]Design, error)
	// DesignData отдаёт архив zip по sha. Нет архива: ErrNotFound.
	DesignData(ctx context.Context, sha string) ([]byte, error)
}

// DesignTx это запись архивов дизайна в транзакции.
type DesignTx interface {
	// SaveDesign пишет архив. Архив с таким sha уже есть: строка прежняя.
	SaveDesign(d Design) error
	// HasDesign говорит, есть ли архив с таким sha.
	HasDesign(sha string) (bool, error)
}
