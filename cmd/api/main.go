package main

import (
	"frofy/internal/db"
	"frofy/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	g := gin.Default()

	db := db.NewPostgresDB("host=localhost user=postgres password=SA dbname=golang port=5432 sslmode=disable")

	if err := db.AutoMigrate(&user.User{}); err != nil {
		panic(err)
	}

	userRepo := user.NewUserRepo(db)
	userService := user.NewUserService(userRepo)
	userHandler := user.NewUserHandler(userService)

	api := g.Group("/api")
	user.RegisterRoutes(api, userHandler)

	if err := g.Run(":8000"); err != nil {
		panic(err)
	}
}
