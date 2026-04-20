package controller

import (
	"go-rag/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type InsertRequest struct {
	Content string `json:"content"`
}
type AskRequest struct {
	Query string `json:"query"`
}

func InsertHandler(c *gin.Context) {
	var req InsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//err := rag.Insert(req.Content)
	//err := service.Insert(req.Content)
	err := service.InsertWithChunk(req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "insert successfully"})
}
func AskHandler(c *gin.Context) {
	var req AskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//answer, err := rag.Ask(req.Query)
	answer, err := service.Ask(req.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"answer": answer})
}
