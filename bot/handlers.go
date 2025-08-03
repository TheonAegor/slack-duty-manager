package bot

import (
	"fmt"
	"log"
	"strings"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

// handleSlashCommand обрабатывает slash команды
func (b *Bot) handleSlashCommand(evt socketmode.Event) {
	cmd, ok := evt.Data.(slack.SlashCommand)
	if !ok {
		log.Printf("Неожиданный тип данных: %T", evt.Data)
		return
	}

	// Подтверждаем получение команды
	b.socketClient.Ack(*evt.Request)

	var response string
	switch cmd.Command {
	case "/oncall-add":
		response = b.handleAddUser(cmd)
	case "/oncall-remove":
		response = b.handleRemoveUser(cmd)
	case "/oncall-rotate":
		response = b.handleRotateNow(cmd)
	case "/oncall-list":
		response = b.handleListUsers(cmd)
	case "/oncall-status":
		response = b.handleStatus(cmd)
	default:
		response = "Неизвестная команда"
	}

	// Отправляем ответ
	_, _, err := b.client.PostMessage(cmd.ChannelID, slack.MsgOptionText(response, false))
	if err != nil {
		log.Printf("Ошибка отправки ответа: %v", err)
	}
}

// handleAddUser добавляет пользователя в список дежурных
func (b *Bot) handleAddUser(cmd slack.SlashCommand) string {
	userID := strings.TrimSpace(cmd.Text)
	if userID == "" {
		return "❌ Использование: `/oncall-add @пользователь`"
	}

	// Удаляем префикс @ если он есть
	userID = strings.TrimPrefix(userID, "@")

	// Проверяем, что это корректный ID пользователя (начинается с U)
	if !strings.HasPrefix(userID, "U") {
		return "❌ Некорректный ID пользователя. Используйте @упоминание пользователя"
	}

	// Добавляем пользователя
	if b.state.AddUser(userID) {
		if err := b.storage.Save(b.state); err != nil {
			return fmt.Sprintf("❌ Ошибка сохранения: %v", err)
		}
		return fmt.Sprintf("✅ Пользователь <@%s> добавлен в список дежурных", userID)
	}

	return fmt.Sprintf("ℹ️ Пользователь <@%s> уже в списке дежурных", userID)
}

// handleRemoveUser удаляет пользователя из списка дежурных
func (b *Bot) handleRemoveUser(cmd slack.SlashCommand) string {
	userID := strings.TrimSpace(cmd.Text)
	if userID == "" {
		return "❌ Использование: `/oncall-remove @пользователь`"
	}

	// Удаляем префикс @ если он есть
	userID = strings.TrimPrefix(userID, "@")

	// Проверяем, что это корректный ID пользователя
	if !strings.HasPrefix(userID, "U") {
		return "❌ Некорректный ID пользователя. Используйте @упоминание пользователя"
	}

	// Удаляем пользователя
	if b.state.RemoveUser(userID) {
		if err := b.storage.Save(b.state); err != nil {
			return fmt.Sprintf("❌ Ошибка сохранения: %v", err)
		}
		return fmt.Sprintf("✅ Пользователь <@%s> удален из списка дежурных", userID)
	}

	return fmt.Sprintf("ℹ️ Пользователь <@%s> не найден в списке дежурных", userID)
}

// handleRotateNow принудительно меняет дежурного
func (b *Bot) handleRotateNow(cmd slack.SlashCommand) string {
	if len(b.state.Users) == 0 {
		return "❌ Нет пользователей в списке дежурных"
	}

	// Переключаем на следующего пользователя
	newOnCallUser := b.state.NextUser()

	// Сохраняем состояние
	if err := b.storage.Save(b.state); err != nil {
		return fmt.Sprintf("❌ Ошибка сохранения: %v", err)
	}

	// Обновляем usergroup в Slack
	if err := b.updateUsergroup([]string{newOnCallUser}); err != nil {
		return fmt.Sprintf("❌ Ошибка обновления usergroup: %v", err)
	}

	return fmt.Sprintf("🔄 Дежурный сменен! Новый дежурный: <@%s>", newOnCallUser)
}

// handleListUsers показывает список всех дежурных
func (b *Bot) handleListUsers(cmd slack.SlashCommand) string {
	if len(b.state.Users) == 0 {
		return "📋 Список дежурных пуст"
	}

	var userList strings.Builder
	userList.WriteString("📋 Список дежурных:\n")

	for i, userID := range b.state.Users {
		marker := ""
		if i == b.state.CurrentIndex {
			marker = " 👈 *текущий дежурный*"
		}
		userList.WriteString(fmt.Sprintf("%d. <@%s>%s\n", i+1, userID, marker))
	}

	return userList.String()
}

// handleStatus показывает текущий статус дежурства
func (b *Bot) handleStatus(cmd slack.SlashCommand) string {
	if len(b.state.Users) == 0 {
		return "❌ Нет пользователей в списке дежурных"
	}

	currentUser := b.state.GetCurrentUser()
	lastRotation := "не указано"
	if !b.state.LastRotation.IsZero() {
		lastRotation = b.state.LastRotation.Format("2006-01-02 15:04:05")
	}

	return fmt.Sprintf(
		"📊 *Статус дежурства:*\n"+
			"👤 Текущий дежурный: <@%s>\n"+
			"📅 Последняя смена: %s\n"+
			"👥 Всего в списке: %d чел.",
		currentUser, lastRotation, len(b.state.Users),
	)
}
