package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func registerProductRoutes(router *gin.Engine, db *sql.DB) {
	router.GET("/products", func(c *gin.Context) {
		rows, err := db.Query(productSelect + " ORDER BY products.id")
		if err != nil {
			log.Println("Не удалось получить товары:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить товары"})
			return
		}
		defer rows.Close()

		products, err := scanProducts(rows)
		if err != nil {
			log.Println("Ошибка при чтении товаров:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось прочитать товар"})
			return
		}

		c.JSON(http.StatusOK, products)
	})

	router.GET("/products/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id товара"})
			return
		}

		var product Product
		err = db.QueryRow(productSelect+" WHERE products.id = ?", id).Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.CategoryID,
			&product.CategoryName,
			&product.Description,
			&product.ImageURL,
		)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "товар не найден"})
			return
		}
		if err != nil {
			log.Println("Не удалось получить товар:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить товар"})
			return
		}

		c.JSON(http.StatusOK, product)
	})

	router.POST("/product", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		var product Product
		if err := c.ShouldBindJSON(&product); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}

		_, err := db.Exec(
			"INSERT INTO products (name, price, stock, category_id, description, image_url) VALUES (?, ?, ?, ?, ?, ?)",
			product.Name,
			product.Price,
			product.Stock,
			product.CategoryID,
			product.Description,
			product.ImageURL,
		)
		if err != nil {
			log.Println("Не удалось сохранить товар:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось сохранить товар"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "товар добавлен"})
	})

	router.PUT("/products/:id", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id товара"})
			return
		}

		var product Product
		if err := c.ShouldBindJSON(&product); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}

		result, err := db.Exec(
			"UPDATE products SET name = ?, price = ?, stock = ?, category_id = ?, description = ?, image_url = ? WHERE id = ?",
			product.Name,
			product.Price,
			product.Stock,
			product.CategoryID,
			product.Description,
			product.ImageURL,
			id,
		)
		if err != nil {
			log.Println("Не удалось изменить товар:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось изменить товар"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Println("Не удалось проверить изменение товара:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при проверке товара"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "товар не найден"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "товар изменён"})
	})

	router.DELETE("/products/:id", requireAuth(db), requireAdmin(), func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id товара"})
			return
		}

		result, err := db.Exec("DELETE FROM products WHERE id = ?", id)
		if err != nil {
			log.Println("Не удалось удалить товар:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось удалить товар"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Println("Не удалось проверить удаление товара:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при проверке товара"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "товар не найден"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "товар удалён"})
	})
}
