package main

import (
	"awesomeProject/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	routes.SetupRouter(r)

	r.Run()
}
