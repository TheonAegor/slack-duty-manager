package bot

import (
	"fmt"
	"log"
	"strings"

	"github.com/TheonAegor/slack-duty-manager/config"
	"github.com/TheonAegor/slack-duty-manager/models"
	"github.com/TheonAegor/slack-duty-manager/storage"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

// Bot структура Slack бота для управления дежурством
type Bot struct {
	client       *slack.Client
	socketClient *socketmode.Client
	config       *config.Config
	storage      storage.Storage
	state        *models.OnCallState
}

// New создает новый экземпляр бота
func New(cfg *config.Config, store storage.Storage) (*Bot, error) {
	// Создаем Slack клиенты
	client := slack.New(cfg.SlackBotToken, slack.OptionDebug(cfg.Debug))
	socketClient := socketmode.New(client, socketmode.OptionDebug(cfg.Debug))

	// Загружаем состояние из хранилища
	state, err := store.Load()
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки состояния: %v", err)
	}

	bot := &Bot{
		client:       client,
		socketClient: socketClient,
		config:       cfg,
		storage:      store,
		state:        state,
	}

	// Если UsergroupID не установлен, пытаемся найти usergroup
	if state.UsergroupID == "" {
		if err := bot.findUsergroup(); err != nil {
			log.Printf("Предупреждение: не удалось найти usergroup: %v", err)
		}
	}

	return bot, nil
}

// Start запускает бота
func (b *Bot) Start() {
	// Обработчик событий
	go func() {
		for evt := range b.socketClient.Events {
			switch evt.Type {
			case socketmode.EventTypeSlashCommand:
				b.handleSlashCommand(evt)
			case socketmode.EventTypeConnecting:
				log.Println("Подключение к Slack...")
			case socketmode.EventTypeConnected:
				log.Println("Подключен к Slack")
			case socketmode.EventTypeConnectionError:
				log.Println("Ошибка подключения. Переподключение...")
			}
		}
	}()

	// Запускаем Socket Mode
	if err := b.socketClient.Run(); err != nil {
		log.Printf("Ошибка запуска Socket Mode: %v", err)
	}
}

// RotateOnCallUser выполняет смену дежурного (вызывается планировщиком)
func (b *Bot) RotateOnCallUser() {
	if len(b.state.Users) == 0 {
		log.Println("Нет пользователей для дежурства")
		return
	}

	// Переключаем на следующего пользователя
	newOnCallUser := b.state.NextUser()

	// Сохраняем состояние
	if err := b.storage.Save(b.state); err != nil {
		log.Printf("Ошибка сохранения состояния: %v", err)
		return
	}

	// Обновляем usergroup в Slack
	if err := b.updateUsergroup([]string{newOnCallUser}); err != nil {
		log.Printf("Ошибка обновления usergroup: %v", err)
		return
	}

	// Отправляем уведомление в канал
	if b.config.NotifyChannelID != "" {
		message := fmt.Sprintf("🔄 Смена дежурного! Новый дежурный: <@%s>", newOnCallUser)
		b.sendMessage(b.config.NotifyChannelID, message)
	}

	log.Printf("Дежурный сменен на пользователя: %s", newOnCallUser)
}

// findUsergroup ищет usergroup по handle
func (b *Bot) findUsergroup() error {
	usergroups, err := b.client.GetUserGroups(slack.GetUserGroupsOptionIncludeUsers(false))
	if err != nil {
		return err
	}

	for _, ug := range usergroups {
		if ug.Handle == b.config.UsergroupHandle {
			b.state.UsergroupID = ug.ID
			return b.storage.Save(b.state)
		}
	}

	return fmt.Errorf("usergroup с handle '%s' не найден", b.config.UsergroupHandle)
}

// updateUsergroup обновляет членов usergroup
func (b *Bot) updateUsergroup(userIDs []string) error {
	if b.state.UsergroupID == "" {
		return fmt.Errorf("UsergroupID не установлен")
	}

	_, err := b.client.UpdateUserGroupMembers(b.state.UsergroupID, strings.Join(userIDs, ","))
	return err
}

// sendMessage отправляет сообщение в канал
func (b *Bot) sendMessage(channelID, message string) {
	_, _, err := b.client.PostMessage(channelID, slack.MsgOptionText(message, false))
	if err != nil {
		log.Printf("Ошибка отправки сообщения: %v", err)
	}
}
