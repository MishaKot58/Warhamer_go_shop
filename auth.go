package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookieName = "warhammer_session"
const sessionDuration = 7 * 24 * time.Hour

func normalizeEmail(email string) (string, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", false
	}
	return email, true
}

func createSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, int(sessionDuration.Seconds()), "/", "", c.Request.TLS != nil, true)
}

func clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", c.Request.TLS != nil, true)
}

func requireAuth(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "требуется вход"})
			return
		}

		var user PublicUser
		err = db.QueryRow(`
			SELECT users.id, users.full_name, users.email, users.role
			FROM sessions
			JOIN users ON users.id = sessions.user_id
			WHERE sessions.token = ?
		`, token).Scan(&user.ID, &user.FullName, &user.Email, &user.Role)
		if err == sql.ErrNoRows {
			clearSessionCookie(c)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "сессия недействительна"})
			return
		}
		if err != nil {
			log.Println("Не удалось проверить сессию:", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "не удалось проверить вход"})
			return
		}

		c.Set("currentUser", user)
		c.Next()
	}
}

func requireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("currentUser")
		account, ok := user.(PublicUser)
		if !exists || !ok || account.Role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "доступ только для администратора"})
			return
		}
		c.Next()
	}
}

func registerAuthRoutes(router *gin.Engine, db *sql.DB) {
	router.POST("/auth/register", func(c *gin.Context) {
		var request AuthRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}

		request.FullName = strings.TrimSpace(request.FullName)
		email, validEmail := normalizeEmail(request.Email)
		if request.FullName == "" || len(request.FullName) > 120 || !validEmail || len(request.Password) < 8 || len(request.Password) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "проверьте имя, почту и пароль (не менее 8 символов)"})
			return
		}

		passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Println("Не удалось создать хеш пароля:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать аккаунт"})
			return
		}

		var existingUser int
		if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&existingUser); err != nil {
			log.Println("Не удалось проверить почту пользователя:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать аккаунт"})
			return
		}
		if existingUser > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "аккаунт с такой почтой уже существует"})
			return
		}

		result, err := db.Exec(
			"INSERT INTO users (full_name, email, password_hash) VALUES (?, ?, ?)",
			request.FullName,
			email,
			string(passwordHash),
		)
		if err != nil {
			log.Println("Не удалось создать пользователя:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать аккаунт"})
			return
		}
		userID, err := result.LastInsertId()
		if err != nil {
			log.Println("Не удалось получить id пользователя:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать аккаунт"})
			return
		}
		user := PublicUser{ID: int(userID), FullName: request.FullName, Email: email, Role: "customer"}

		c.JSON(http.StatusCreated, gin.H{"message": "аккаунт создан", "user": user})
	})

	router.POST("/auth/login", func(c *gin.Context) {
		var request AuthRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "неверный JSON"})
			return
		}

		email, validEmail := normalizeEmail(request.Email)
		if !validEmail || request.Password == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "неверная почта или пароль"})
			return
		}

		var user PublicUser
		var passwordHash string
		err := db.QueryRow(
			"SELECT id, full_name, email, role, password_hash FROM users WHERE email = ?",
			email,
		).Scan(&user.ID, &user.FullName, &user.Email, &user.Role, &passwordHash)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "неверная почта или пароль"})
			return
		}
		if err != nil {
			log.Println("Не удалось найти пользователя:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось выполнить вход"})
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(request.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "неверная почта или пароль"})
			return
		}

		token, err := createSessionToken()
		if err != nil {
			log.Println("Не удалось создать сессию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось выполнить вход"})
			return
		}

		if _, err := db.Exec(
			"INSERT INTO sessions (user_id, token) VALUES (?, ?)",
			user.ID,
			token,
		); err != nil {
			log.Println("Не удалось сохранить сессию:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось выполнить вход"})
			return
		}

		setSessionCookie(c, token)
		c.JSON(http.StatusOK, gin.H{"message": "вход выполнен", "user": user})
	})

	router.POST("/auth/logout", func(c *gin.Context) {
		token, err := c.Cookie(sessionCookieName)
		if err == nil && token != "" {
			if _, err := db.Exec("DELETE FROM sessions WHERE token = ?", token); err != nil {
				log.Println("Не удалось завершить сессию:", err)
				clearSessionCookie(c)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось завершить сессию"})
				return
			}
		}

		clearSessionCookie(c)
		c.JSON(http.StatusOK, gin.H{"message": "выход выполнен"})
	})

	router.GET("/auth/me", requireAuth(db), func(c *gin.Context) {
		user, _ := c.Get("currentUser")
		c.JSON(http.StatusOK, user)
	})
}
