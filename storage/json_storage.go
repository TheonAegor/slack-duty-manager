package storage

import (
	"encoding/json"
	"github.com/TheonAegor/slack-duty-manager/models"
	"os"
)

// JSONStorage реализация хранилища на основе JSON файла
type JSONStorage struct {
	filename string
}

// NewJSONStorage создает новое JSON хранилище
func NewJSONStorage(filename string) *JSONStorage {
	return &JSONStorage{filename: filename}
}

// Save сохраняет состояние в JSON файл
func (s *JSONStorage) Save(state *models.OnCallState) error {
	file, err := os.Create(s.filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(state)
}

// Load загружает состояние из JSON файла
func (s *JSONStorage) Load() (*models.OnCallState, error) {
	file, err := os.Open(s.filename)
	if err != nil {
		if os.IsNotExist(err) {
			// Если файл не существует, возвращаем пустое состояние
			return &models.OnCallState{
				Users:        []string{},
				CurrentIndex: 0,
			}, nil
		}
		return nil, err
	}
	defer file.Close()

	var state models.OnCallState
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&state)
	return &state, err
}
