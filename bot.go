package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// Структуры для Telegram API
type Update struct {
	UpdateID int     `json:"update_id"`
	Message  Message `json:"message"`
}

type Message struct {
	MessageID int    `json:"message_id"`
	Text      string `json:"text"`
	Chat      Chat   `json:"chat"`
	From      User   `json:"from"`
}

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type UpdatesResponse struct {
	OK     bool     `json:"ok"`
	Result []Update `json:"result"`
}

// Основной бот
type ExpenseBot struct {
	token   string
	host    string
	storage *ExpenseStorage
}

func NewExpenseBot(token string) *ExpenseBot {
	return &ExpenseBot{
		token:   token,
		host:    "api.telegram.org",
		storage: NewExpenseStorage("expenses.json"),
	}
}

// Основной метод запуска бота
func (b *ExpenseBot) Start() {
	offset := 0
	
	for {
		updates, err := b.getUpdates(offset, 100)
		if err != nil {
			log.Printf("Ошибка получения обновлений: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}
		
		for _, update := range updates {
			offset = update.UpdateID + 1
			
			// Обрабатываем сообщение
			if update.Message.Text != "" {
				b.handleMessage(update.Message)
			}
		}
		
		time.Sleep(1 * time.Second)
	}
}

// Обработчик сообщений
func (b *ExpenseBot) handleMessage(msg Message) {
	text := strings.TrimSpace(msg.Text)
	userID := msg.From.ID
	chatID := msg.Chat.ID
	
	log.Printf("[%s (%d)]: %s", msg.From.Username, userID, text)
	
	// Команда /start
	if text == "/start" {
		response := `💰 *Бот для учета расходов* 💰

Я помогу тебе следить за расходами!

*Основные команды:*
/add [сумма] [категория] [комментарий] - добавить расход
/today - расходы за сегодня
/month - расходы за месяц
/stats - полная статистика
/categories - расходы по категориям
/clear - очистить все данные
/help - помощь

*Примеры:*
/add 500 продукты хлеб, молоко
/add 1500 транспорт такси
/add 3000 развлечения кино`

		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /help
	if text == "/help" {
		response := `📋 *Справка по командам:*

*Добавление расходов:*
/add 500 продукты - добавить 500 руб на продукты
/add 150 такси - добавить 150 руб на такси
Можно добавить комментарий: /add 300 кафе обед с коллегами

*Просмотр расходов:*
/today - что потратил сегодня
/month - расходы за текущий месяц
/stats - все расходы
/categories - статистика по категориям

*Управление:*
/clear - удалить ВСЕ данные (осторожно!)`

		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /add
	if strings.HasPrefix(text, "/add") {
		b.handleAddCommand(chatID, userID, text)
		return
	}
	
	// Команда /today
	if text == "/today" {
		expenses, total := b.storage.GetTodayExpenses(userID)
		
		if len(expenses) == 0 {
			b.sendMessage(chatID, "✅ Сегодня вы еще ничего не потратили!")
			return
		}
		
		response := fmt.Sprintf("📅 *Расходы за сегодня* (%s)\n\n", time.Now().Format("02.01.2006"))
		
		for _, exp := range expenses {
			timeStr := exp.Date.Format("15:04")
			response += fmt.Sprintf("🕒 %s - *%.2f руб* - %s", timeStr, exp.Amount, exp.Category)
			if exp.Comment != "" {
				response += fmt.Sprintf(" (%s)", exp.Comment)
			}
			response += "\n"
		}
		
		response += fmt.Sprintf("\n💰 *Итого за сегодня: %.2f руб*", total)
		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /month
	if text == "/month" {
		expenses, total := b.storage.GetMonthExpenses(userID)
		
		if len(expenses) == 0 {
			b.sendMessage(chatID, "📊 За этот месяц расходов нет.")
			return
		}
		
		monthName := time.Now().Month().String()
		response := fmt.Sprintf("📊 *Расходы за %s*\n\n", monthName)
		
		// Группируем по дням
		daysMap := make(map[string]float64)
		for _, exp := range expenses {
			day := exp.Date.Format("02.01")
			daysMap[day] += exp.Amount
		}
		
		// Выводим по дням
		for day, amount := range daysMap {
			response += fmt.Sprintf("📅 %s: *%.2f руб*\n", day, amount)
		}
		
		response += fmt.Sprintf("\n💰 *Итого за месяц: %.2f руб*", total)
		
		// Средний расход в день
		daysInMonth := time.Now().Day()
		average := total / float64(daysInMonth)
		response += fmt.Sprintf("\n📈 *Среднедневной расход: %.2f руб*", average)
		
		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /stats
	if text == "/stats" {
		expenses, total := b.storage.GetAllExpenses(userID)
		
		if len(expenses) == 0 {
			b.sendMessage(chatID, "📊 У вас пока нет записанных расходов.")
			return
		}
		
		response := fmt.Sprintf("📊 *Вся статистика*\n")
		response += fmt.Sprintf("📈 Всего записей: %d\n", len(expenses))
		response += fmt.Sprintf("💰 Общая сумма: *%.2f руб*\n\n", total)
		
		// Последние 10 расходов
		response += "*Последние расходы:*\n"
		count := 0
		for _, exp := range expenses {
			if count >= 10 {
				break
			}
			dateStr := exp.Date.Format("02.01 15:04")
			response += fmt.Sprintf("📅 %s - *%.2f руб* - %s", dateStr, exp.Amount, exp.Category)
			if exp.Comment != "" {
				response += fmt.Sprintf(" (%s)", exp.Comment)
			}
			response += "\n"
			count++
		}
		
		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /categories
	if text == "/categories" {
		stats := b.storage.GetCategoryStats(userID)
		
		if len(stats) == 0 {
			b.sendMessage(chatID, "📊 Нет данных по категориям.")
			return
		}
		
		response := "📊 *Расходы по категориям:*\n\n"
		
		var total float64
		for category, amount := range stats {
			response += fmt.Sprintf("🏷️ %s: *%.2f руб*\n", category, amount)
			total += amount
		}
		
		response += fmt.Sprintf("\n💰 *Итого: %.2f руб*", total)
		b.sendMessage(chatID, response)
		return
	}
	
	// Команда /clear
	if text == "/clear" {
		response := "⚠️ *ВНИМАНИЕ!*\n\nВы уверены, что хотите удалить ВСЕ свои расходы?\n\nДля подтверждения отправьте: /clear_confirm"
		b.sendMessage(chatID, response)
		return
	}
	
	if text == "/clear_confirm" {
		count := b.storage.ClearUserExpenses(userID)
		response := fmt.Sprintf("✅ Удалено %d записей о расходах.", count)
		b.sendMessage(chatID, response)
		return
	}
	
	// Если просто число - предлагаем добавить как расход
	if amount, err := strconv.ParseFloat(text, 64); err == nil {
		response := fmt.Sprintf("💸 Вы ввели сумму: *%.2f руб*\n\nХотите добавить как расход? Отправьте:\n\n/add %.2f [категория] [комментарий]\n\nНапример: /add %.2f продукты хлеб, молоко", amount, amount, amount)
		b.sendMessage(chatID, response)
		return
	}
	
	// Неизвестная команда
	b.sendMessage(chatID, "🤔 Не понимаю команду. Отправьте /help для списка команд.")
}

// Обработчик команды /add
func (b *ExpenseBot) handleAddCommand(chatID int64, userID int64, text string) {
	parts := strings.SplitN(text, " ", 4)
	
	if len(parts) < 3 {
		b.sendMessage(chatID, "❌ Неправильный формат. Используйте:\n/add [сумма] [категория] [комментарий]\n\nПример: /add 500 продукты хлеб, молоко")
		return
	}
	
	// Парсим сумму
	amountStr := parts[1]
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		b.sendMessage(chatID, "❌ Сумма должна быть положительным числом.")
		return
	}
	
	// Получаем категорию
	category := parts[2]
	
	// Получаем комментарий (если есть)
	comment := ""
	if len(parts) >= 4 {
		comment = parts[3]
	}
	
	// Добавляем расход
	expense := b.storage.AddExpense(userID, amount, category, comment)
	
	// Формируем ответ
	dateStr := expense.Date.Format("02.01.2006 15:04")
	response := fmt.Sprintf("✅ *Расход добавлен!*\n\n")
	response += fmt.Sprintf("💰 Сумма: *%.2f руб*\n", expense.Amount)
	response += fmt.Sprintf("🏷️ Категория: %s\n", expense.Category)
	if comment != "" {
		response += fmt.Sprintf("📝 Комментарий: %s\n", comment)
	}
	response += fmt.Sprintf("📅 Дата: %s\n\n", dateStr)
	
	// Добавляем статистику за сегодня
	todayExpenses, todayTotal := b.storage.GetTodayExpenses(userID)
	response += fmt.Sprintf("📊 *Сегодня:* %d расходов на *%.2f руб*", len(todayExpenses), todayTotal)
	
	b.sendMessage(chatID, response)
}

// Методы для работы с Telegram API
func (b *ExpenseBot) getUpdates(offset, limit int) ([]Update, error) {
	u := url.URL{
		Scheme: "https",
		Host:   b.host,
		Path:   path.Join("bot"+b.token, "getUpdates"),
	}
	
	q := u.Query()
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))
	q.Add("timeout", "30")
	u.RawQuery = q.Encode()
	
	resp, err := http.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var updates UpdatesResponse
	if err := json.Unmarshal(body, &updates); err != nil {
		return nil, err
	}
	
	if !updates.OK {
		return nil, fmt.Errorf("telegram api error")
	}
	
	return updates.Result, nil
}

func (b *ExpenseBot) sendMessage(chatID int64, text string) {
	u := url.URL{
		Scheme: "https",
		Host:   b.host,
		Path:   path.Join("bot"+b.token, "sendMessage"),
	}
	
	q := u.Query()
	q.Add("chat_id", strconv.FormatInt(chatID, 10))
	q.Add("text", text)
	q.Add("parse_mode", "Markdown")
	u.RawQuery = q.Encode()
	
	http.Get(u.String())
}