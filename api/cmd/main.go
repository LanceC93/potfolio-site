package main

import ( 
	"github.com/gin-gonic/gin"
	"api/go-web/internal/posts"
	"api/go-web/internal/db"
)


func main() {
	router := gin.Default()
	db, _ := db.Connect()
	posts.RegisterRoutes(router, db)
	router.Run("0.0.0.0:8080")
}
