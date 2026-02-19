package handlers

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/yowai-m0/game-collection/database"
	"github.com/yowai-m0/game-collection/utils"
)

// отметить игру пройденной (case 7)
func MarkCompleted() {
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

	answer := utils.ReadString("Вы прошли эту игру? (да/нет): ")
	answer = strings.ToLower(answer)

	if answer == "да" || answer == "yes" {
		_, err = database.Conn.Exec(context.Background(),
			"UPDATE games SET completed = true WHERE id = $1", gameID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Игра отмечена как пройденная!")
	} else {
		fmt.Println("Игра не отмечена")
	}
}

// показать непройденные игры (case 8)
func ShowNotCompleted() {
	rows, err := database.Conn.Query(context.Background(),
		"SELECT title FROM games WHERE completed = false")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("=== НЕПРОЙДЕННЫЕ ИГРЫ ===")
	found := false
	for rows.Next() {
		var title string
		err = rows.Scan(&title)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" - %s\n", title)
		found = true
	}

	if !found {
		fmt.Println("Все игры пройдены!")
	}
}

// показать пройденные игры (case 9)
func ShowCompleted() {
	rows, err := database.Conn.Query(context.Background(),
		"SELECT title FROM games WHERE completed = true")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("=== ПРОЙДЕННЫЕ ИГРЫ ===")
	found := false
	for rows.Next() {
		var title string
		err = rows.Scan(&title)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" - %s\n", title)
		found = true
	}

	if !found {
		fmt.Println("Нет пройденных игр")
	}
}