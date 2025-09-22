package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/bot"
	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/config"
	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/database"
	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/reminder"
)

func main() {

	// Загрузка конфигурации приложения
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Не удалось загрузить конфигурацию: %v", err)
	}

	// Подключение к базе данных
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer db.Close()

	// Создание экземпляра Telegram бота
	botInstance, err := bot.NewBot(cfg, db)
	if err != nil {
		log.Printf("Не удалось создать бота: %v", err)
	}

	// Создание планировщика напоминаний
	scheduler := reminder.NewScheduler(db, botInstance.GetAPI())

	go scheduler.Start()
	defer scheduler.Stop()

	go botInstance.Start()

	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan

	log.Printf("Отключение")
}
