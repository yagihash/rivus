package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type login struct {
	User string `form:"user" binding:"required"`
	Pass string `form:"pass" binding:"required"`
}

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong "+c.Query("name"))
	})
	r.POST("/login", func(c *gin.Context) {
		var l login
		if err := c.ShouldBind(&l); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": l.User})
	})
	_ = r.Run(":8080")
}
