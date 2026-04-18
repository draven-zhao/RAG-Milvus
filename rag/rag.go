package rag

import (
	"go-rag/embedding"
	"go-rag/llm"
	"go-rag/milvus"
)

// 写入知识
func Insert(content string) error {
	// 转向量
	vec, err := embedding.GetEmbedding(content)
	if err != nil {
		return err
	}
	// 写入milvus
	if err = milvus.Insert(vec, content); err != nil {
		return err
	}
	return nil
}
func Ask(query string) (string, error) {
	vec, err := embedding.GetEmbedding(query)
	if err != nil {
		return "", err
	}
	docs, err := milvus.Search(vec)
	if err != nil {
		return "", err
	}
	context := ""
	for _, d := range docs {
		context += d + "\n"
	}
	return llm.Generate(query, context)
}
