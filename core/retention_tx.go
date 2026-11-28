package core

import (
	"context"
	"time"
)

// RetentionStore это чтение имён устройств с читающего соединения.
type RetentionStore interface {
	// DeviceNames отдаёт свои имена устройств абонента по HWID.
	DeviceNames(ctx context.Context, userID int64) (map[string]string, error)
	// AppIcon отдаёт свою иконку кабинета и когда её задали. Своей иконки нет: ErrNotFound.
	AppIcon(ctx context.Context) ([]byte, time.Time, error)
}

// RetentionTx это запись имён устройств внутри транзакции.
type RetentionTx interface {
	DeviceNames(userID int64) (map[string]string, error)
	// SetDeviceName задаёт имя устройства, повторный вызов заменяет его.
	SetDeviceName(userID int64, hwid, name string, at time.Time) error
	// DeleteDeviceNames стирает имя устройства, пустой hwid стирает имена всех устройств абонента.
	DeleteDeviceNames(userID int64, hwid string) error
	// SaveAppIcon задаёт свою иконку кабинета, повторный вызов заменяет её.
	SaveAppIcon(png []byte, at time.Time) error
	// DeleteAppIcon возвращает иконку по умолчанию.
	DeleteAppIcon() error
}
