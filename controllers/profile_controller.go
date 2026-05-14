package controllers

import (
	"backend/config"
	"backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateProfile(c *gin.Context) {

	var profile models.Profile

	if err := c.ShouldBindJSON(&profile); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request",
		})

		return
	}

	result := config.DB.Create(&profile)

	if result.Error != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "cannot save data",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "save data success",
		"id":      profile.ID,
	})
}