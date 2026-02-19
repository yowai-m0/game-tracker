package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

var Conn *pgx.Conn 

func Connect() {
    err := godotenv.Load()
    
    if err != nil {
        log.Fatal("Ошибка загрузки .env файла", err)
    }

    host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbname := os.Getenv("DB_NAME")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

    fmt.Println("host:", host)

	connStr := fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		host, port, dbname, user, password)

	Conn, err = pgx.Connect(context.Background(), connStr)
	if err != nil {
		log.Fatal("Ошибка подключения", err)
	}
	fmt.Println("Успешно подключено")
}

func CreateTables() {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS games (
        id SERIAL PRIMARY KEY,
        title TEXT NOT NULL,
        developer TEXT,
        year INT,
        genre TEXT,
        platform TEXT,
        completed BOOLEAN DEFAULT false
        )`,

        `CREATE TABLE IF NOT EXISTS genres (
        id SERIAL PRIMARY KEY,
        name TEXT UNIQUE
        )`,

        `CREATE TABLE IF NOT EXISTS sessions (
        id SERIAL PRIMARY KEY, 
        game_id INT REFERENCES games(id),
        hours DECIMAL,
        date DATE DEFAULT CURRENT_DATE
        )`,

        `CREATE TABLE IF NOT EXISTS achievements (
        id SERIAL PRIMARY KEY, 
        game_id INT REFERENCES games(id),
        name TEXT,
        unlocked BOOLEAN DEFAULT false
        )`,
    }

    for _, q := range queries {
        _, err := Conn.Exec(context.Background(), q)
        if err != nil {
            log.Fatal("Ошибка создания таблицы:", err)
        }
    }
    fmt.Println("Все таблицы созданы")

}