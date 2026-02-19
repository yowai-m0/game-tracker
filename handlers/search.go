package handlers

import (
    "fmt"
    "context"
    "log"

    "github.com/yowai-m0/game-collection/database"
	"github.com/yowai-m0/game-collection/utils"
)

// поиск игры по жанру (case 3)
func SearchByGenre() {
	genre := utils.ReadString("Введите жанр: ")

	rows, err := database.Conn.Query(context.Background(),
		"SELECT title, developer, year, platform FROM games WHERE genre = $1", genre)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Printf("Игры %s жанра:\n", genre)
	found := false
	for rows.Next() {
		var title, developer, platform string
		var year int

		err = rows.Scan(&title, &developer, &year, &platform)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" - %s (%d года) от %s (платформа - %s)\n", title, year, developer, platform)
		found = true
	}

	if !found {
		fmt.Println("Игры такого жанра не найдены")
	}
}

// поиск игр по разработчику (case 4)
func SearchByDeveloper() {
	developer := utils.ReadString("Введите разработчика: ")

	rows, err := database.Conn.Query(context.Background(),
		"SELECT title, year, genre, platform FROM games WHERE developer = $1", developer)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Printf("Игры от разработчика %s:\n", developer)
	found := false
	for rows.Next() {
		var title, genre, platform string
		var year int

		err = rows.Scan(&title, &year, &genre, &platform)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" - %s (%d) | %s | %s\n", title, year, genre, platform)
		found = true
	}

	if !found {
		fmt.Println("Игры от этого разработчика не найдены")
	}
}