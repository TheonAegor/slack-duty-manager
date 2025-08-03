package storage

import "github.com/TheonAegor/slack-duty-manager/models"

// Storage интерфейс для работы с постоянным хранилищем
type Storage interface {
	Save(state *models.OnCallState) error
	Load() (*models.OnCallState, error)
}
