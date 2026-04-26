package main

import (
	"RealtimeChat/internal/chat"
	"RealtimeChat/internal/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("/token", http.GetToken)
	chat.SetupRoutes(router)

	router.Run(":3030")
}
