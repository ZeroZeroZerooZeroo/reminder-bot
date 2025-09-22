package reminder

import (
	"fmt"
	"log"
	"time"

	"github.com/ZeroZeroZerooZeroo/reminder-bot/internal/database"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

// Структура планировщика, отвечающая за периодическую проверку и отправку напоминаний
type Scheduler struct {
	db       *database.Database
	bot      *tgbotapi.BotAPI
	ticker   *time.Ticker
	stopChan chan bool
}

// Конструктор для создания нового экземпляра планировщика
func NewScheduler(db *database.Database, bot *tgbotapi.BotAPI) *Scheduler {
	return &Scheduler{
		db:       db,
		bot:      bot,
		ticker:   time.NewTicker(30 * time.Second),
		stopChan: make(chan bool),
	}
}

// Запускает планировщик в бесконечном цикле
func (s *Scheduler) Start() {
	log.Println("Запуск планировщика напоминаний")

	for {
		select {
		case <-s.ticker.C:
			s.checkReminders()
		case <-s.stopChan:
			s.ticker.Stop()
			return

		}
	}
}

// Останавливает работу планировщика
func (s *Scheduler) Stop() {
	s.stopChan <- true
}

// Проверяет ожидающие напоминания и отправляет их пользователям
func (s *Scheduler) checkReminders() {
	reminders, err := s.db.GetPendingReminders()
	if err != nil {
		log.Printf("Ошибка при получении ожидающих напоминаний: %v", err)
		return
	}

	for _, reminder := range reminders {
		msg := tgbotapi.NewMessage(reminder.UserID, fmt.Sprintf("⏰ Напоминание:\n%s", reminder.Message))

		if _, err := s.bot.Send(msg); err != nil {
			log.Printf("Не удалось отправить напоминание пользователю %d: %v", reminder.UserID, err)
			continue
		}

		if err := s.db.MarkReminderCompleted(reminder.ID); err != nil {
			log.Printf("Ошибка при отметке напоминания %d как выполненного: %v", reminder.ID, err)
		} else {
			log.Printf("Успешно отправленное напоминание пользователю %d", reminder.UserID)
		}
	}
}
