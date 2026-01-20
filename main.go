package main

import (
	"log"
	"os"
)

func main() {
	// Получаем токен из аргументов командной строки
	token := os.Getenv("bot_token")
	//token := "8548189699:AAG3k2Vn5wdB_tjL6uxS3x7GVvQvXtamEtQ"
	// Создаем бота
	bot := NewExpenseBot(token)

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
