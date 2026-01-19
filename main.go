package main

import (
	"flag"
	"log"
)

func main() {
	// Получаем токен из аргументов командной строки
	token := flag.String("token", "", "Telegram Bot Token")
	flag.Parse()

	if *token == "" {
		log.Fatal("❌ Токен не указан. Используйте: go run main.go -token=ВАШ_ТОКЕН")
	}

	// Создаем бота
	bot := NewExpenseBot(*token)
	
	log.Println("🤖 Бот для учета расходов запущен...")
	log.Println("📝 Команды:")
	log.Println("   /start - начало работы")
	log.Println("   /help - помощь")
	log.Println("   /add 500 продукты - добавить трату")
	log.Println("   /today - расходы за сегодня")
	log.Println("   /month - расходы за этот месяц")
	log.Println("   /stats - вся статистика")
	log.Println("   /clear - очистить все данные")

	// Запускаем бота
	bot.Start()
}