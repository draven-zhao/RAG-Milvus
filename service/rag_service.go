package service

import (
	"go-rag/embedding"
	"go-rag/llm"
	"go-rag/milvus"
	"go-rag/splitter"
)

// Insert 文档写入（支持chunk）
func Insert(content string) error {
	chunks := splitter.SplitText(content, 300)
	for _, chunk := range chunks {
		vec, err := embedding.GetEmbedding(chunk)
		if err != nil {
			return err
		}
		if err = milvus.Insert(vec, chunk); err != nil {
			return err
		}
	}
	return nil
}
func Ask(query string) (string, error) {
	vec, _ := embedding.GetEmbedding(query)
	docs, _ := milvus.SearchTopk(vec, 10)
	// rerank
	rereranked, _ := llm.Rerank(query, docs)
	//拼接top3
	context := ""
	for i := 0; i < 3 && i < len(rereranked); i++ {
		context += rereranked[i] + "\n"
	}
	return llm.Generate(query, context)
}
