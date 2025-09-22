package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/ru"
)

// Главный обработчик входящих сообщений
func (b *Bot) handleMessage(message *tgbotapi.Message) {

	err := b.db.CreateUser(
		message.Chat.ID,
		message.From.UserName,
		message.From.FirstName,
		message.From.LastName,
	)
	if err != nil {
		log.Printf("Не удалось создать пользователя: %v", err)
	}

	switch {
	case message.IsCommand():
		b.handleCommand(message)
	default:
		b.handleText(message)
	}
}

// Обрабатывает команды от пользователя
func (b *Bot) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		b.handleStart(message)
	case "help":
		b.handleHelp(message)
	case "new":
		b.handleNewReminder(message)
	case "list":
		b.handleListReminders(message)
	//TODO: Реализовать функцию отмены
	// case "cancel":
	// 	b.handleCancelReminder(message)
	default:
		b.SendMessage(message.Chat.ID, "Неизвестная команда. Используйте /help для списка команд.")
	}
}

// Обрабатывает команду /start
func (b *Bot) handleStart(message *tgbotapi.Message) {
	text := `👋 Привет! Я бот-напоминалка.

📝 Я могу помочь тебе не забывать о важных делах.

Доступные команды:
/new - создать новое напоминание
/list - посмотреть все напоминания
/cancel - отменить напоминание(В разработке)
/help - помощь

Просто напиши мне "напомни в 15:30 купить молоко" или используй команды!`
	b.SendMessage(message.Chat.ID, text)
}

// Обрабатывает команду /help
func (b *Bot) handleHelp(message *tgbotapi.Message) {
	text := `ℹ️ Доступные команды:

/new - создать новое напоминание
/list - посмотреть все напоминания
/cancel - отменить напоминание(В разработке)
/help - помощь

Примеры:
• "напомни в 15:30 купить молоко"
• "напомни через 2 часа позвонить маме"
• "напомни завтра в 10:00 встреча"`
	b.SendMessage(message.Chat.ID, text)
}

// Обрабатывает команду /new
func (b *Bot) handleNewReminder(message *tgbotapi.Message) {
	text := `Чтобы создать напоминание, напиши в формате:
"напомни [время] [текст напоминания]"

Примеры:
• "напомни в 15:30 купить молоко"
• "напомни через 2 часа позвонить маме"
• "напомни завтра в 10:00 встреча"`
	b.SendMessage(message.Chat.ID, text)
}

// Обрабатывает команду /list
func (b *Bot) handleListReminders(message *tgbotapi.Message) {
	reminders, err := b.db.GetUserPendingReminders(message.Chat.ID)
	if err != nil {
		log.Printf("Не удалось получить напоминания: %v", err)
		b.SendMessage(message.Chat.ID, "Ошибка при получении напоминаний")
		return
	}

	if len(reminders) == 0 {
		b.SendMessage(message.Chat.ID, "У вас нет активных напоминаний")
		return
	}

	var response strings.Builder
	response.WriteString("📋 Ваши напоминания:\n\n")

	for i, reminder := range reminders {
		status := "✅"
		if !reminder.IsCompleted {
			status = "⏰"
		}
		response.WriteString(fmt.Sprintf("%s %d. %s - %s\n", status, i+1, reminder.RemindTime.Local().Format("02.01.2006 15:04"), reminder.Message))

	}
	b.SendMessage(message.Chat.ID, response.String())
}

// Обрабатывает обычные текстовые сообщения
func (b *Bot) handleText(message *tgbotapi.Message) {
	text := strings.ToLower(message.Text)

	if strings.HasPrefix(text, "напомни") {
		b.parseAndCreateReminder(message)
	} else {
		b.SendMessage(message.Chat.ID, "Я не понимаю эту команду. Используйте /help для справки.")
	}
}

// Парсит текст сообщения и создает напоминание
func (b *Bot) parseAndCreateReminder(message *tgbotapi.Message) {
	w := when.New(nil)
	w.Add(ru.All...)
	w.Add(common.All...)

	result, err := w.Parse(message.Text, time.Now())
	if err != nil || result == nil {
		b.SendMessage(message.Chat.ID, "Не могу распознать время. Пример: 'напомни в 15:30 купить молоко'")
		return
	}

	reminderText := strings.Replace(message.Text, result.Text, "", 1)
	reminderText = strings.TrimSpace(reminderText)

	if reminderText == "" {
		b.SendMessage(message.Chat.ID, "Укажите текст напоминания. Пример: 'напомни в 15:30 купить молоко'")
		return
	}

	err = b.db.CreateReminder(message.Chat.ID, reminderText, result.Time.UTC())
	if err != nil {
		log.Printf("Failed to create reminder: %v", err)
		b.SendMessage(message.Chat.ID, "Ошибка при создании напоминания")
		return
	}

	userLocalTime := result.Time.Local()

	response := fmt.Sprintf("✅ Напоминание создано!\n📅 Когда: %s\n📝 Текст: %s",
		userLocalTime.Format("02.01.2006 15:04"),
		reminderText)
	b.SendMessage(message.Chat.ID, response)
}
