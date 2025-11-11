package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/api/v1/transactions", getTransactions)
	router.POST("/api/v1/transactions", generateTestTransactions)

	router.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		//err := database.Ping()
		//if err == nil {
		//	c.JSON(http.StatusOK, gin.H{"ok": true})
		//} else {
		//	c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false})
		//}
	})

	router.GET("/favicon.ico", func(c *gin.Context) {
		c.Writer.WriteHeader(http.StatusNoContent)
	})

	router.GET("/openapi.yml", func(c *gin.Context) {
		c.Header("content-type", "text/yaml; charset=UTF-8")

		contents, err := os.ReadFile("/var/www/api/openapi.yml")
		if err != nil {
			c.Writer.WriteHeader(http.StatusNotFound)
			return
		}
		c.String(http.StatusOK, string(contents))
	})

	return router
}
