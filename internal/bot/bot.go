package bot

import (
	"log"

	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/config"
	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/database"
	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/reminder"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

// Основная структура телеграм бота
type Bot struct {
	api       *tgbotapi.BotAPI
	db        *database.Database
	scheduler *reminder.Scheduler
}

// Создает новый экземпляр бота
func NewBot(cfg *config.Config, db *database.Database) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, err
	}

	bot := &Bot{
		api: api,
		db:  db,
	}

	bot.api.Debug = false

	log.Printf("Авторизованный %s", &bot.api.Self.UserName)

	return bot, nil
}

// Запускает бота и начинает прослушивать входящие сообщения
func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := b.api.GetUpdatesChan(u)
	if err != nil {
		log.Printf("Ошибка при получении канала обновлений: %v", err)
		return
	}
	for update := range updates {
		if update.Message == nil {
			continue
		}

		go b.handleMessage(update.Message)
	}
}

// Отправляет текстовое сообщение в указанный чат
func (b *Bot) SendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("Не удалось отправить сообщение: %v", err)

	}
}

// Возвращает клиент Telegram API
func (b *Bot) GetAPI() *tgbotapi.BotAPI {
	return b.api
}
