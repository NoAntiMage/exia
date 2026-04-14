package api

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"msg": "pong",
	})
}

func Undo(c *gin.Context) {
	c.JSON(200, gin.H{
		"msg": "undo",
	})
}

func Debug(c *gin.Context) {
	buf := make([]byte, 1024)
	_, err := c.Request.Body.Read(buf)
	fmt.Println(string(buf))
	if err != nil {
		buf = []byte("err")
	}
	c.JSON(200, buf)
}

func GetSystemInfo(c *gin.Context) {
	body := map[string]any{
		"version": "1.0.0",
		"exia":    "v1",
	}
	Succ(c, body)
}
