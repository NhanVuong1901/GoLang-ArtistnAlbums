package main

import (
	"server1/internal/album"
	"server1/internal/auth"
	"server1/internal/database"
	"server1/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()
	router := gin.Default()
	router.POST("/login", user.LoginHandler)

	api := router.Group("/api")
	api.Use(auth.AuthMiddleware())

	// NOTE: Homeworks 1
	api.GET("/albums", album.GetAllHandler)
	api.GET("/albums/:id", album.GetOneHandler)
	api.POST("/albums", album.CreateAlbumHandler)
	api.PUT("/albums/:id", album.UpdateAlbumHandler)
	api.PATCH("/albums/:id", album.PatchAlbumHandler)
	// ====

	// NOTE: Homeworks 2
	// Kết nối với MySQL/MongoDB

	// NOTE: Homeworks 3 (Tùy chọn)
	// Khởi tạo UI cho server

	api.DELETE("/albums/:id", album.DeleteAlbumHandler)

	router.Run(":9999")
}
