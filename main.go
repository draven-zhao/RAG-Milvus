package main

import (
	"github.com/gin-gonic/gin"
	"go-rag/route"
)

func main() {
	r := gin.Default()
	route.Api(r)
	r.Run(":8080")
}
