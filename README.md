# Reminder Bot 🤖⏰

[![Go Version](https://img.shields.io/badge/Go-1.25.1%2B-blue.svg)](https://golang.org)
[![Telegram Bot API](https://img.shields.io/badge/Telegram%20Bot%20API-Go%20Library-brightgreen.svg)](https://github.com/go-telegram-bot-api/telegram-bot-api)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Database-informational.svg)](https://www.postgresql.org)

Надежный Telegram-бот для управления напоминаниями. 

---

## 📖 Оглавление

- [Reminder Bot 🤖⏰](#reminder-bot-)
  - [📖 Оглавление](#-оглавление)
  - [🚀 О проекте](#-о-проекте)
  - [✨ Функциональность](#-функциональность)
  - [🛠 Технологии](#-технологии)
  - [📸 Скриншоты](#-скриншоты)
    - [Работа с ботом](#работа-с-ботом)

---

## 🚀 О проекте

Reminder Bot — это Telegram-бот на Go. Его основная задача — принимать от пользователей сообщения с напоминаниями, сохранять их в базу данных PostgreSQL и отправлять уведомления точно в указанное время.


## ✨ Функциональность

*   **Установка напоминания:** Создание напоминания с помощью простого сообщения.
    *   Пример: `Напомни через 2 часа позвонить маме`
*   **Список активных напоминаний:** Просмотр всех ваших ожидающих напоминаний командой `/list`.

## 🛠 Технологии

*   **Язык программирования:** [Go (Golang)](https://golang.org/)
*   **Telegram Bot Framework:** [go-telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api) - популярная библиотека для работы с Bot API.
*   **База данных:** [PostgreSQL](https://www.postgresql.org/) - реляционная СУБД для надежного хранения данных напоминаний и пользователей.

## 📸 Скриншоты

### Работа с ботом

| Создание напоминания | Список активных напоминаний |
| :------------------: | :-------------------------: |
| ![Создание напоминания](images/remind.png) | ![Список напоминаний](images/list.png) |

