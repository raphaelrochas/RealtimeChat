package chat

import "github.com/gin-gonic/gin"

func SetupRoutes(router *gin.Engine) {
	hub := CreateHub()
	go hub.Run()

	router.GET("/ws/messaging", func(c *gin.Context) {
		ServewsMessaging(hub, c)
	})
}
