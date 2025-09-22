package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

type Database struct {
	*sql.DB
}

// Устанавливает соединение с базой данных
func Connect(databaseURL string) (*Database, error) {
	// TODO: мб перети на SQLite
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть базу данных: %v", err)
	}
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("не удалось проверить связь с базой данных: %v", err)
	}

	db.SetMaxOpenConns(2)
	db.SetConnMaxIdleTime(5 * time.Minute)

	log.Println("Успешно подключен к базе данных")
	return &Database{db}, nil

}

// Создает нового пользователя или обновляет существующего по chatID
func (db *Database) CreateUser(chatID int64, username, firstName, lastName string) error {
	query := `INSERT INTO users (chat_id, username, first_name, last_name, created_at)
	VALUES ($1,$2,$3,$4,NOW())
	ON CONFLICT (chat_id) DO UPDATE SET
	username = EXCLUDED.username,
	first_name = EXCLUDED.first_name,
	last_name = EXCLUDED.last_name `

	_, err := db.Exec(query, chatID, username, firstName, lastName)
	return err
}

// Создает новое напоминание для пользователя
func (db *Database) CreateReminder(userID int64, message string, remindTime time.Time) error {
	// TODO: Сделать время создания локальным для пользователя
	query := `INSERT INTO reminders (user_id,message,remind_time,is_completed,created_at)
	VALUES ($1,$2,$3, false,NOW())`

	_, err := db.Exec(query, userID, message, remindTime)
	return err
}

// Возвращает список всех напоминаний, которые готовы к отправке
func (db *Database) GetPendingReminders() ([]Reminder, error) {
	query := `SELECT id,user_id,message,remind_time,is_completed,created_at
	FROM reminders WHERE is_completed = false AND remind_time<=NOW()`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []Reminder
	for rows.Next() {
		var r Reminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Message, &r.RemindTime, &r.IsCompleted, &r.CreatedAt); err != nil {
			return nil, err
		}
		reminders = append(reminders, r)
	}
	return reminders, nil

}

// Помечает напоминание как выполненное
func (db *Database) MarkReminderCompleted(reminderID int64) error {
	query := `UPDATE reminders SET is_completed = true WHERE id = $1`
	_, err := db.Exec(query, reminderID)
	return err
}

// Возвращает все напоминания пользователя
func (db *Database) GetUserReminders(userID int64) ([]Reminder, error) {
	query := ` SELECT id, message, remind_time, is_completed, created_at FROM reminders
	WHERE user_id =$1 ORDER BY remind_time ASC`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var reminders []Reminder

	for rows.Next() {
		var r Reminder
		if err := rows.Scan(&r.ID, &r.Message, &r.RemindTime, &r.IsCompleted, &r.CreatedAt); err != nil {
			return nil, err
		}
		reminders = append(reminders, r)

	}

	return reminders, nil
}

// Возвращает только невыполненные напоминания пользователя
func (db *Database) GetUserPendingReminders(chat_id int64) ([]Reminder, error) {
	query := `SELECT id, user_id, message, remind_time, is_completed, created_at
	FROM reminders WHERE user_id = $1 AND is_completed = false`

	rows, err := db.Query(query, chat_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []Reminder
	for rows.Next() {
		var r Reminder
		if err := rows.Scan(&r.ID, &r.UserID, &r.Message, &r.RemindTime, &r.IsCompleted, &r.CreatedAt); err != nil {
			return nil, err
		}
		reminders = append(reminders, r)
	}

	return reminders, nil
}
