package models

import "time"

// OnCallState хранит текущее состояние дежурств
type OnCallState struct {
    Users          []string    `json:"users"`           // Список пользователей для дежурства
    CurrentIndex   int         `json:"current_index"`   // Индекс текущего дежурного
    LastRotation   time.Time   `json:"last_rotation"`   // Время последней смены
    UsergroupID    string      `json:"usergroup_id"`    // ID usergroup в Slack
}

// AddUser добавляет пользователя в список дежурных
func (s *OnCallState) AddUser(userID string) bool {
    for _, user := range s.Users {
        if user == userID {
            return false // Пользователь уже в списке
        }
    }
    s.Users = append(s.Users, userID)
    return true
}

// RemoveUser удаляет пользователя из списка дежурных
func (s *OnCallState) RemoveUser(userID string) bool {
    for i, user := range s.Users {
        if user == userID {
            s.Users = append(s.Users[:i], s.Users[i+1:]...)
            // Корректируем текущий индекс если необходимо
            if s.CurrentIndex >= len(s.Users) && len(s.Users) > 0 {
                s.CurrentIndex = 0
            } else if s.CurrentIndex > i {
                s.CurrentIndex--
            }
            return true
        }
    }
    return false // Пользователь не найден
}

// GetCurrentUser возвращает ID текущего дежурного
func (s *OnCallState) GetCurrentUser() string {
    if len(s.Users) == 0 {
        return ""
    }
    if s.CurrentIndex >= len(s.Users) {
        s.CurrentIndex = 0
    }
    return s.Users[s.CurrentIndex]
}

// NextUser переключает на следующего дежурного
func (s *OnCallState) NextUser() string {
    if len(s.Users) == 0 {
        return ""
    }
    s.CurrentIndex = (s.CurrentIndex + 1) % len(s.Users)
    s.LastRotation = time.Now()
    return s.GetCurrentUser()
}
