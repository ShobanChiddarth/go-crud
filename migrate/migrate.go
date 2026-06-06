package main

import (
	"github.com/shobanchiddarth/go-crud/initializers"
	"github.com/shobanchiddarth/go-crud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnecToDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}