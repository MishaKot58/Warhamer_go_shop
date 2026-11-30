package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "warhammer_shop.db")
	if err != nil {
		log.Fatal("Не удалось открыть подключение:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Не удалось подключиться к SQLite:", err)
	}

	log.Println("Подключение к SQLite установлено")

	router := gin.Default()

	registerAuthRoutes(router, db)
	registerProductRoutes(router, db)
	registerCategoryRoutes(router, db)
	registerOrderRoutes(router, db)
	registerWebRoutes(router)

	if err := router.Run(":8080"); err != nil {
		log.Println("Ошибка запуска сервера:", err)
	}
}
