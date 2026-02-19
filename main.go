package main

import (
	"context"
	"fmt"
	"log"

	"github.com/yowai-m0/game-collection/database"
	"github.com/yowai-m0/game-collection/handlers"
	"github.com/yowai-m0/game-collection/utils"
)

func main() {
	database.Connect()
	if database.Conn == nil {
		log.Fatal("Не удалось подключиться к БД")
	}
	database.CreateTables()

	for {
		Menu()
		choice, ok := utils.ReadInt("Выберите действие: ")
		if !ok {
			fmt.Println("Ошибка ввода!")
			continue
		}

		switch choice {
		case 1:
			handlers.ShowAllGames()
		case 2:
			handlers.AddGame()
		case 3:
			handlers.SearchByGenre()
		case 4:
			handlers.SearchByDeveloper()
		case 5:
			handlers.AddSession()
		case 6:
			handlers.TopGames()
		case 7:
			handlers.MarkCompleted()
		case 8:
			handlers.ShowNotCompleted()
		case 9:
			handlers.ShowCompleted()
		case 10:
			handlers.AddAchievement()
		case 11:
			handlers.ShowAchievements()
		case 0:
			fmt.Println("Пока!")
			database.Conn.Close(context.Background())
			return
		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func Menu() {
	fmt.Println("\n===== МОЯ КОЛЛЕКЦИЯ ИГР =====")
	fmt.Println("1. Показать все игры")
	fmt.Println("2. Добавить новую игру")
	fmt.Println("3. Найти игры по жанру")
	fmt.Println("4. Найти игры по разработчику")
	fmt.Println("5. Добавить игровую сессию")
	fmt.Println("6. Топ игр по часам")
	fmt.Println("7. Отметить игру пройденной")
	fmt.Println("8. Показать непройденные игры")
	fmt.Println("9. Показать пройденные игры")
	fmt.Println("10. Добавить достижение")
	fmt.Println("11. Показать достижения игры")
	fmt.Println("0. Выход")
}