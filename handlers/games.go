package handlers

import (
    "context"
    "fmt"
    "log"
    "github.com/yowai-m0/game-collection/database"
    "github.com/yowai-m0/game-collection/models"
    "github.com/yowai-m0/game-collection/utils"
)

func ShowAllGames() {
    rows, err := database.Conn.Query(context.Background(),
        "SELECT id, title, developer, year, genre, platform FROM games ORDER BY id")
    if err != nil {
        log.Fatal(err)
    }
    defer rows.Close()

    fmt.Println("==== СПИСОК ИГРЫ ====")
    fmt.Println("ID | Название | Разработчик | Год | Жанр | Платформа")

    for rows.Next() {
        var g models.Game 
        err = rows.Scan(&g.ID, &g.Title, &g.Developer, &g.Year, &g.Genre, &g.Platform)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  %d  |  %s  |  %s  |  %d  |  %s  |  %s\n",
			g.ID, g.Title, g.Developer, g.Year, g.Genre, g.Platform)
	}
}

func AddGame() {
    title := utils.ReadString("Введите название игры: ")
    developer := utils.ReadString("Введите разработчика: ")

    year, ok := utils.ReadInt("Введите год выпуска: ")
    if !ok {
        fmt.Println("Ошибка: год должен быть числом")
        return
    }

    genre := utils.ReadString("Введите жанр: ")
    platform := utils.ReadString("Введите платформу: ")

    _, err := database.Conn.Exec(context.Background(),
        "INSERT INTO games (title, developer, year, genre, platform) VALUES ($1, $2, $3, $4, $5)",
        title, developer, year, genre, platform)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Игра %s добавлена\n", title)
}