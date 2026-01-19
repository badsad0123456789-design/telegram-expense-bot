package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

// Структура для хранения расхода
type Expense struct {
	ID       int       `json:"id"`
	UserID   int64     `json:"user_id"`
	Amount   float64   `json:"amount"`
	Category string    `json:"category"`
	Comment  string    `json:"comment"`
	Date     time.Time `json:"date"`
}

// Структура для хранения всех расходов
type ExpenseStorage struct {
	Expenses []Expense `json:"expenses"`
	FileName string    `json:"-"`
}

// Создаем новое хранилище
func NewExpenseStorage(fileName string) *ExpenseStorage {
	storage := &ExpenseStorage{
		FileName: fileName,
	}
	storage.load()
	return storage
}

// Загружаем данные из файла
func (s *ExpenseStorage) load() {
	// Проверяем существует ли файл
	if _, err := os.Stat(s.FileName); os.IsNotExist(err) {
		// Если файла нет - создаем пустой массив
		s.Expenses = []Expense{}
		return
	}

	data, err := os.ReadFile(s.FileName)
	if err != nil {
		// Если ошибка чтения - создаем пустой массив
		s.Expenses = []Expense{}
		return
	}

	// Пытаемся распарсить JSON
	if err := json.Unmarshal(data, &s); err != nil {
		// Если JSON битый - создаем пустой массив
		s.Expenses = []Expense{}
	}
}

// Сохраняем данные в файл
func (s *ExpenseStorage) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка сериализации: %v", err)
	}

	err = os.WriteFile(s.FileName, data, 0644)
	if err != nil {
		return fmt.Errorf("ошибка записи в файл: %v", err)
	}

	return nil
}

// Добавляем расход
func (s *ExpenseStorage) AddExpense(userID int64, amount float64, category, comment string) Expense {
	expense := Expense{
		ID:       len(s.Expenses) + 1,
		UserID:   userID,
		Amount:   amount,
		Category: category,
		Comment:  comment,
		Date:     time.Now(),
	}

	s.Expenses = append(s.Expenses, expense)

	// Игнорируем ошибку сохранения для простоты
	_ = s.save()

	return expense
}

// Получаем расходы за сегодня
func (s *ExpenseStorage) GetTodayExpenses(userID int64) ([]Expense, float64) {
	today := time.Now().Format("2006-01-02")
	var todayExpenses []Expense
	var total float64

	for _, expense := range s.Expenses {
		if expense.UserID == userID && expense.Date.Format("2006-01-02") == today {
			todayExpenses = append(todayExpenses, expense)
			total += expense.Amount
		}
	}

	return todayExpenses, total
}

// Получаем расходы за текущий месяц
func (s *ExpenseStorage) GetMonthExpenses(userID int64) ([]Expense, float64) {
	now := time.Now()
	year, month, _ := now.Date()
	var monthExpenses []Expense
	var total float64

	for _, expense := range s.Expenses {
		if expense.UserID == userID {
			expenseYear, expenseMonth, _ := expense.Date.Date()
			if expenseYear == year && expenseMonth == month {
				monthExpenses = append(monthExpenses, expense)
				total += expense.Amount
			}
		}
	}

	return monthExpenses, total
}

// Получаем все расходы пользователя
func (s *ExpenseStorage) GetAllExpenses(userID int64) ([]Expense, float64) {
	var userExpenses []Expense
	var total float64

	for _, expense := range s.Expenses {
		if expense.UserID == userID {
			userExpenses = append(userExpenses, expense)
			total += expense.Amount
		}
	}

	// Сортируем по дате (новые сначала)
	sort.Slice(userExpenses, func(i, j int) bool {
		return userExpenses[i].Date.After(userExpenses[j].Date)
	})

	return userExpenses, total
}

// Получаем расходы по категориям
func (s *ExpenseStorage) GetCategoryStats(userID int64) map[string]float64 {
	stats := make(map[string]float64)

	for _, expense := range s.Expenses {
		if expense.UserID == userID {
			stats[expense.Category] += expense.Amount
		}
	}

	return stats
}

// Очищаем все расходы пользователя
func (s *ExpenseStorage) ClearUserExpenses(userID int64) int {
	var remaining []Expense
	count := 0

	for _, expense := range s.Expenses {
		if expense.UserID != userID {
			remaining = append(remaining, expense)
		} else {
			count++
		}
	}

	s.Expenses = remaining
	_ = s.save()

	return count
}

// Удаляем конкретный расход по ID
func (s *ExpenseStorage) DeleteExpense(userID int64, expenseID int) bool {
	for i, expense := range s.Expenses {
		if expense.UserID == userID && expense.ID == expenseID {
			s.Expenses = append(s.Expenses[:i], s.Expenses[i+1:]...)
			_ = s.save()
			return true
		}
	}
	return false
}

// Получаем расходы за определенный период
func (s *ExpenseStorage) GetExpensesByDateRange(userID int64, startDate, endDate time.Time) ([]Expense, float64) {
	var result []Expense
	var total float64

	for _, expense := range s.Expenses {
		if expense.UserID == userID &&
			!expense.Date.Before(startDate) &&
			!expense.Date.After(endDate) {
			result = append(result, expense)
			total += expense.Amount
		}
	}

	return result, total
}
