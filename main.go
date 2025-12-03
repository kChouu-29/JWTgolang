package main

import (
	"jwtgolang/controller"
	"jwtgolang/initializers"
	"jwtgolang/middleware"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnv()
	initializers.ConnectDB()
	initializers.SyncDB()
}

func main() {
	r := gin.Default()
	r.POST("/signup", controller.SignUP)
	r.POST("/login", controller.Login)
	r.GET("/validate", middleware.RequireAuth, controller.Validate)
	r.Run()
}
