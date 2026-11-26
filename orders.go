package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var orderStatuses = map[string]bool{
	"new":        true,
	"processing": true,
	"shipped":    true,
	"completed":  true,
	"cancelled":  true,
}

func registerOrderRoutes(router *gin.Engine, db *sql.DB) {
	router.POST("/orders", requireAuth(db), func(c *gin.Context) {
		var request CreateOrderRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}

		request.FullName = strings.TrimSpace(request.FullName)
		request.Phone = strings.TrimSpace(request.Phone)
		request.Address = strings.TrimSpace(request.Address)
		if request.FullName == "" || request.Phone == "" || request.Address == "" || len(request.Items) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "укажите ФИО, телефон, адрес и товары"})
			return
		}

		seenProducts := make(map[int]bool)
		for _, item := range request.Items {
			if item.ProductID < 1 || item.Quantity < 1 || seenProducts[item.ProductID] {
				c.JSON(http.StatusBadRequest, gin.H{"error": "проверьте товары и их количество"})
				return
			}
			seenProducts[item.ProductID] = true
		}

		userValue, exists := c.Get("currentUser")
		user, ok := userValue.(PublicUser)
		if !exists || !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "требуется вход"})
			return
		}

		tx, err := db.Begin()
		if err != nil {
			log.Println("Не удалось начать создание заказа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
			return
		}
		defer tx.Rollback()

		var totalAmount int64
		for _, item := range request.Items {
			var price int64
			err := tx.QueryRow("SELECT price FROM products WHERE id = ?", item.ProductID).Scan(&price)
			if err == sql.ErrNoRows {
				c.JSON(http.StatusBadRequest, gin.H{"error": "один из товаров не найден"})
				return
			}
			if err != nil {
				log.Println("Не удалось получить цену товара:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
				return
			}
			if price < 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "у товара указана неверная цена"})
				return
			}
			totalAmount += price * int64(item.Quantity)
		}

		result, err := tx.Exec(
			"INSERT INTO orders (user_id, full_name, phone, address, total_amount) VALUES (?, ?, ?, ?, ?)",
			user.ID,
			request.FullName,
			request.Phone,
			request.Address,
			totalAmount,
		)
		if err != nil {
			log.Println("Не удалось сохранить заказ:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
			return
		}
		orderID, err := result.LastInsertId()
		if err != nil {
			log.Println("Не удалось получить id заказа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
			return
		}

		for _, item := range request.Items {
			if _, err := tx.Exec(
				"INSERT INTO order_product (order_id, product_id, quantity) VALUES (?, ?, ?)",
				orderID,
				item.ProductID,
				item.Quantity,
			); err != nil {
				log.Println("Не удалось сохранить товар заказа:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
				return
			}
		}

		if err := tx.Commit(); err != nil {
			log.Println("Не удалось завершить создание заказа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать заказ"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message":      "заказ создан",
			"order_id":     orderID,
			"total_amount": totalAmount,
		})
	})

	adminOrders := router.Group("/admin/orders")
	adminOrders.Use(requireAuth(db), requireAdmin())
	adminOrders.GET("", func(c *gin.Context) {
		rows, err := db.Query(`
			SELECT id, user_id, full_name, phone, address, status, total_amount, created_at, updated_at
			FROM orders
			ORDER BY id DESC
		`)
		if err != nil {
			log.Println("Не удалось получить заказы:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить заказы"})
			return
		}

		orders := make([]Order, 0)
		for rows.Next() {
			var order Order
			if err := rows.Scan(
				&order.ID,
				&order.UserID,
				&order.FullName,
				&order.Phone,
				&order.Address,
				&order.Status,
				&order.TotalAmount,
				&order.CreatedAt,
				&order.UpdatedAt,
			); err != nil {
				rows.Close()
				log.Println("Не удалось прочитать заказ:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось прочитать заказ"})
				return
			}
			orders = append(orders, order)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			log.Println("Ошибка при чтении заказов:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при чтении заказов"})
			return
		}
		rows.Close()

		for i := range orders {
			itemRows, err := db.Query(`
				SELECT order_product.product_id, COALESCE(products.name, ''), order_product.quantity
				FROM order_product
			LEFT JOIN products ON products.id = order_product.product_id
			WHERE order_product.order_id = ?
		`, orders[i].ID)
			if err != nil {
				log.Println("Не удалось получить состав заказа:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить состав заказа"})
				return
			}
			orders[i].Items = make([]OrderItem, 0)
			for itemRows.Next() {
				var item OrderItem
				if err := itemRows.Scan(&item.ProductID, &item.ProductName, &item.Quantity); err != nil {
					itemRows.Close()
					log.Println("Не удалось прочитать товар заказа:", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось прочитать товар заказа"})
					return
				}
				orders[i].Items = append(orders[i].Items, item)
			}
			if err := itemRows.Err(); err != nil {
				itemRows.Close()
				log.Println("Ошибка при чтении товаров заказа:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при чтении товаров заказа"})
				return
			}
			itemRows.Close()
		}

		c.JSON(http.StatusOK, orders)
	})

	adminOrders.PUT("/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id заказа"})
			return
		}

		var request UpdateOrderRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}
		if !orderStatuses[request.Status] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный статус заказа"})
			return
		}

		result, err := db.Exec(
			"UPDATE orders SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
			request.Status,
			id,
		)
		if err != nil {
			log.Println("Не удалось изменить заказ:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось изменить заказ"})
			return
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Println("Не удалось проверить изменение заказа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка при проверке заказа"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "заказ не найден"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "статус заказа изменён"})
	})
}
