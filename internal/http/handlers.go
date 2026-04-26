package http

import (
	"RealtimeChat/pkg/auth"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type formDTO struct {
	UserID   uuid.UUID `json:"user_id" binding:"required"`
	Username string    `json:"username" binding:"required"`
	RoomID   string    `json:"room_id" binding:"required"`
}

func GetToken(c *gin.Context) {
	var form formDTO

	if err := c.ShouldBindBodyWithJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "wrong data form "})
		return
	}

	token, err := auth.TokenGenerator(form.UserID, form.Username, form.RoomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate the token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
