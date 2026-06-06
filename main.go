package main

import (
	"github.com/gin-gonic/gin"
	"github.com/shobanchiddarth/go-crud/controllers"
	"github.com/shobanchiddarth/go-crud/initializers"
)


func init() {
	initializers.LoadEnvVariables()
	initializers.ConnecToDB()
}

func main() {
	r := gin.Default() // router

	r.POST("/posts", controllers.PostsCreate)
	r.GET("/posts", controllers.PostsList)
	r.GET("/posts/:id", controllers.PostShow)
	r.PUT("/posts/:id", controllers.PostUpdate)
	r.DELETE("/posts/delete/:id", controllers.PostsDelete)

	r.Run()
}
