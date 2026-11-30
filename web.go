package main

import "github.com/gin-gonic/gin"

func registerWebRoutes(router *gin.Engine) {
	router.Static("/static", "./static")
	router.GET("/", func(c *gin.Context) {
		c.File("static/index.html")
	})
}
