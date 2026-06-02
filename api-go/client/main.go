package main

import (
	"client/handler"
	"shared/config"
	"shared/db"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := config.Load(".", "./config"); err != nil {
		panic(err)
	}

	if err := db.InitDB(); err != nil {
		panic(err)
	}

	r := gin.Default()

	handler.RegisterAnimeRoutes(r)
	handler.RegisterGraphQLRoutes(r)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
