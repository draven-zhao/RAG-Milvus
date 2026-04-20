package main

import (
	"go-rag/route"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	route.Api(r)
	r.Run(":8080")
}
