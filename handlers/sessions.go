package handlers

import (
	"context"
	"fmt"
	"log"

	"github.com/yowai-m0/game-collection/database"
	"github.com/yowai-m0/game-collection/utils"
)

// добавить игровую сессию (case 5)
func AddSession() {
	// показываем список игр
	rows, err := database.Conn.Query(context.Background(),
		"SELECT id, title FROM games ORDER BY id")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("==== СПИСОК ИГР ====")
	fmt.Println("ID | Название")
	for rows.Next() {
		var id int
		var title string
		err = rows.Scan(&id, &title)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d | %s\n", id, title)
	}

	// ввод ID игры
	gameID, ok := utils.ReadInt("Введите ID игры: ")
	if !ok {
		fmt.Println("Ошибка: ID должен быть числом")
		return
	}

	// проверка существования игры
	var exists bool
	err = database.Conn.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM games WHERE id = $1)", gameID).Scan(&exists)
	if err != nil {
		log.Fatal(err)
	}
	if !exists {
		fmt.Println("Игры с таким ID не существует")
		return
	}

	// ввод часов
	hours, ok := utils.ReadFloat("Введите количество часов: ")
	if !ok {
		fmt.Println("Ошибка: введите число")
		return
	}

	// вставка сессии
	_, err = database.Conn.Exec(context.Background(),
		"INSERT INTO sessions (game_id, hours) VALUES ($1, $2)",
		gameID, hours)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Сессия добавлена! Игра ID %d, %.2f часов\n", gameID, hours)
}

// топ игр по часам (case 6)
func TopGames() {
	rows, err := database.Conn.Query(context.Background(), `
		SELECT games.title, COALESCE(SUM(sessions.hours), 0) as total_hours
		FROM games
		LEFT JOIN sessions ON games.id = sessions.game_id
		GROUP BY games.id, games.title
		ORDER BY total_hours DESC
		LIMIT 5
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("=== ТОП-5 ИГР ПО ЧАСАМ ===")
	found := false
	for rows.Next() {
		var title string
		var hours float64
		err = rows.Scan(&title, &hours)
		if err != nil {
			log.Fatal(err)
		}
		if hours > 0 {
			fmt.Printf("%s - %.2f часов\n", title, hours)
			found = true
		}
	}
	
	if !found {
		fmt.Println("Пока нет данных о сессиях")
	}
}