package main

import (
	"client/handler"
	"shared/db"

	"github.com/gin-gonic/gin"
)

func main() {
	err := db.InitDB()
	if err != nil {
		panic(err)
	}

	r := gin.Default()

	handler.RegisterAnimeRoutes(r)

	err = r.Run(":8080")
	if err != nil {
		panic(err)
	}
}
