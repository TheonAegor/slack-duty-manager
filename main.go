package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TheonAegor/slack-duty-manager/bot"
	"github.com/TheonAegor/slack-duty-manager/config"
	"github.com/TheonAegor/slack-duty-manager/storage"

	"github.com/go-co-op/gocron/v2"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Инициализируем хранилище
	store := storage.NewJSONStorage("data.json")

	// Создаем бота
	slackBot, err := bot.New(cfg, store)
	if err != nil {
		log.Fatalf("Ошибка создания бота: %v", err)
	}

	// Создаем планировщик для ежедневной смены дежурного
	scheduler, err := gocron.NewScheduler(gocron.WithLocation(time.UTC))
	if err != nil {
		log.Fatalf("Ошибка создания планировщика: %v", err)
	}

	// Добавляем задачу на каждый день в указанное время
	_, err = scheduler.NewJob(
		gocron.DailyJob(1, gocron.NewAtTimes(
			gocron.NewAtTime(uint(cfg.DailyRotationHour), 0, 0),
		)),
		gocron.NewTask(slackBot.RotateOnCallUser),
	)
	if err != nil {
		log.Fatalf("Ошибка создания задачи: %v", err)
	}

	// Запускаем планировщик
	scheduler.Start()

	// Запускаем бота
	go slackBot.Start()

	// Ожидаем сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Останавливаем бота...")

	// Корректно завершаем работу
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := scheduler.Shutdown(); err != nil {
		log.Printf("Ошибка остановки планировщика: %v", err)
	}

	slackBot.Stop(ctx)
	log.Println("Бот остановлен")
}
