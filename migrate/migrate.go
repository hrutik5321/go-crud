package main

import (
	"github.com/hrutik5321/go-crud/initializers"
	"github.com/hrutik5321/go-crud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
