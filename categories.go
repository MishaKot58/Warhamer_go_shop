package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func registerCategoryRoutes(router *gin.Engine, db *sql.DB) {
	router.GET("/categories", func(c *gin.Context) {
		rows, err := db.Query("SELECT id, name FROM categories ORDER BY id")
		if err != nil {
			log.Println("Не удалось получить категории:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить категории"})
			return
		}
		defer rows.Close()

		categories := make([]Category, 0)
		for rows.Next() {
			var category Category
			if err := rows.Scan(&category.ID, &category.Name); err != nil {
				log.Println("Не удалось прочитать категорию:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось прочитать категорию"})
				return
			}
			categories = append(categories, category)
		}
		if err := rows.Err(); err != nil {
			log.Println("Ошибка при чтении категорий:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при чтении категорий"})
			return
		}

		c.JSON(http.StatusOK, categories)
	})

	router.GET("/categories/:id/products", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id категории"})
			return
		}

		var categoryExists bool
		if err := db.QueryRow("SELECT EXISTS (SELECT 1 FROM categories WHERE id = ?)", id).Scan(&categoryExists); err != nil {
			log.Println("Не удалось проверить категорию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить категорию"})
			return
		}
		if !categoryExists {
			c.JSON(http.StatusNotFound, gin.H{"error": "категория не найдена"})
			return
		}

		rows, err := db.Query(productSelect+" WHERE products.category_id = ? ORDER BY products.id", id)
		if err != nil {
			log.Println("Не удалось получить товары категории:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить товары категории"})
			return
		}
		defer rows.Close()

		products, err := scanProducts(rows)
		if err != nil {
			log.Println("Не удалось прочитать товары категории:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось прочитать товары категории"})
			return
		}

		c.JSON(http.StatusOK, products)
	})

	router.POST("/categories", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		var category Category
		if err := c.ShouldBindJSON(&category); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}
		category.Name = strings.TrimSpace(category.Name)
		if category.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "название категории не может быть пустым"})
			return
		}

		_, err := db.Exec("INSERT INTO categories (name) VALUES (?)", category.Name)
		if err != nil {
			log.Println("Не удалось создать категорию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать категорию"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "категория добавлена"})
	})

	router.PUT("/categories/:id", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id категории"})
			return
		}

		var category Category
		if err := c.ShouldBindJSON(&category); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}
		category.Name = strings.TrimSpace(category.Name)
		if category.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "название категории не может быть пустым"})
			return
		}

		result, err := db.Exec("UPDATE categories SET name = ? WHERE id = ?", category.Name, id)
		if err != nil {
			log.Println("Не удалось изменить категорию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось изменить категорию"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Println("Не удалось проверить изменение категории:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при проверке категории"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "категория не найдена"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "категория изменена"})
	})

	router.DELETE("/categories/:id", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id категории"})
			return
		}

		result, err := db.Exec("DELETE FROM categories WHERE id = ?", id)
		if err != nil {
			log.Println("Не удалось удалить категорию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось удалить категорию"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Println("Не удалось проверить удаление категории:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при проверке категории"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "категория не найдена"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "категория удалена"})
	})
}
