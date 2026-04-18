package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go-rag/cache"
	"io"
	"net/http"
	"os"
)

// EmbeddingRequest 定义 OpenRouter 嵌入请求结构
type EmbeddingRequest struct {
	Model          string        `json:"model"`
	Input          []interface{} `json:"input"`
	EncodingFormat string        `json:"encoding_format,omitempty"`
}

// EmbeddingResponse 定义 OpenRouter 嵌入响应结构
type EmbeddingResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Error *string `json:"error,omitempty"`
}

// ContentItem 定义内容项结构
type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func GetEmbedding(text string) ([]float32, error) {
	// 1 查缓存
	value, err := cache.Get(text)
	if err == nil {
		var vec []float32
		json.Unmarshal([]byte(value), &vec)
		return vec, nil
	}
	// 实际改成env模式
	apiKey := os.Getenv("OPENROUTER_APIKEY")
	url := "https://openrouter.ai/api/v1/embeddings"
	//构建请求体
	reqBody := EmbeddingRequest{
		Model: "nvidia/llama-nemotron-embed-vl-1b-v2:free",
		Input: []interface{}{
			map[string]interface{}{
				"content": []ContentItem{
					{Type: "text", Text: text},
				},
			},
		},
		EncodingFormat: "float",
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求体失败: %v", err)
	}
	// 创建Http请求
	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API 调用失败: %w", err)
	}
	defer resp.Body.Close()
	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var embeddingResp EmbeddingResponse
	if err = json.Unmarshal(body, &embeddingResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	// 检查错误
	if embeddingResp.Error != nil {
		return nil, fmt.Errorf("API 返回错误: %s", *embeddingResp.Error)
	}
	if len(embeddingResp.Data) == 0 {
		return nil, fmt.Errorf("响应中无嵌入数据")
	}
	// 写缓存
	bytes, _ := json.Marshal(embeddingResp.Data[0].Embedding)
	cache.Set(text, string(bytes))
	// 返回结果
	return embeddingResp.Data[0].Embedding, nil
}
