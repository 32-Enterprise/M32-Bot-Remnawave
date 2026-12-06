package core

import (
	"context"
	"time"
)

// ScreenPhoto это фото экрана бота. Data есть только у одного фото по ключу, список отдаёт размер без файла.
type ScreenPhoto struct {
	Screen    string
	Data      []byte
	Size      int
	Mime      string
	FileID    string
	UpdatedAt time.Time
}

// ScreenPhotoStore это чтение фото экранов с читающего соединения.
type ScreenPhotoStore interface {
	// ScreenPhotos отдаёт все фото без файлов по порядку ключей.
	ScreenPhotos(ctx context.Context) ([]ScreenPhoto, error)
	// ScreenPhoto отдаёт фото экрана с файлом. Нет фото: ErrNotFound.
	ScreenPhoto(ctx context.Context, screen string) (ScreenPhoto, error)
}

// ScreenPhotoTx это запись фото экранов в транзакции.
type ScreenPhotoTx interface {
	// SaveScreenPhoto задаёт фото экрана, повторный вызов заменяет его.
	SaveScreenPhoto(p ScreenPhoto) error
	// DeleteScreenPhoto убирает фото экрана.
	DeleteScreenPhoto(screen string) error
	// SetScreenPhotoFileID меняет file_id, только если он сейчас old: новое фото за это время не затирается.
	SetScreenPhotoFileID(screen, old, fileID string) error
}
