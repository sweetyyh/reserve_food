package router

import (
	"github.com/gin-gonic/gin"

	"yierbubu_project/handler"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	corsConfig := func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
	r.Use(corsConfig)
	r.Static("/assets", "./frontend/dist/assets")
	r.Static("/data", "./frontend/dist/data")
	r.StaticFile("/", "./frontend/dist/index.html")
	r.NoRoute(func(c *gin.Context) {
		c.File("./frontend/dist/index.html")
	})
	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			v1.GET("/menu", handler.GetMenu)
			v1.GET("/ping", handler.Ping)
			v1.POST("/orders", handler.CreateOrder)
		}
	}

	return r
}
