package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"yierbubu_project/store"
)

func GetMenu(c *gin.Context) {
	menu, err := store.ListMenuItems(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "菜单加载失败。"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"menu": menu})
}
