package database

import "time"

// Представляет модель пользователя Telegram в базе данных
type User struct {
	ID        int64     `json:"id"`
	ChatID    int64     `json:"chat_id"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	CreatedAt time.Time `json:"created_at"`
}

// Представляет модель напоминания в базе данных
type Reminder struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"chat_id"`
	Message     string    `json:"message"`
	RemindTime  time.Time `json:"remind_time"`
	IsCompleted bool      `json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
}
