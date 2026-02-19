package handlers

import (
	"context"
	"fmt"
	"log"

	"github.com/yowai-m0/game-collection/database"
	"github.com/yowai-m0/game-collection/utils"
)

// добавить достижение (case 10)
func AddAchievement() {
	gameID, ok := utils.ReadInt("Введите ID игры: ")
	if !ok {
		fmt.Println("Ошибка: ID должен быть числом")
		return
	}

	// проверка существования игры
	var exists bool
	err := database.Conn.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM games WHERE id = $1)", gameID).Scan(&exists)
	if err != nil {
		log.Fatal(err)
	}
	if !exists {
		fmt.Println("Игры с таким ID не существует")
		return
	}

	achievement := utils.ReadString("Введите название достижения: ")

	_, err = database.Conn.Exec(context.Background(),
		"INSERT INTO achievements (game_id, name) VALUES ($1, $2)",
		gameID, achievement)
	if err != nil {
		log.Fatal(err)
	}

	// получаем название игры для вывода
	var title string
	err = database.Conn.QueryRow(context.Background(),
		"SELECT title FROM games WHERE id = $1", gameID).Scan(&title)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Достижение \"%s\" добавлено к игре \"%s\"\n", achievement, title)
}

// показать достижения игры (case 11)
func ShowAchievements() {
	gameID, ok := utils.ReadInt("Введите ID игры: ")
	if !ok {
		fmt.Println("Ошибка: ID должен быть числом")
		return
	}

	// проверка существования игры
	var exists bool
	err := database.Conn.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM games WHERE id = $1)", gameID).Scan(&exists)
	if err != nil {
		log.Fatal(err)
	}
	if !exists {
		fmt.Println("Игры с таким ID не существует")
		return
	}

	// Получаем название игры
	var title string
	err = database.Conn.QueryRow(context.Background(),
		"SELECT title FROM games WHERE id = $1", gameID).Scan(&title)
	if err != nil {
		log.Fatal(err)
	}

	// получаем достижения
	rows, err := database.Conn.Query(context.Background(),
		"SELECT name FROM achievements WHERE game_id = $1", gameID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Printf("Достижения для игры \"%s\":\n", title)
	found := false
	for rows.Next() {
		var name string
		err = rows.Scan(&name)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" - %s\n", name)
		found = true
	}

	if !found {
		fmt.Println("У этой игры пока нет достижений")
	}
}