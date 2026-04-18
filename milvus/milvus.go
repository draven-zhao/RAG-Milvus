package milvus

import (
	"context"
	"fmt"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

// 插入向量数据
func Insert(vector []float32, content string) error {
	//c, err := client.NewGrpcClient(context.Background(), "10.125.138.119:32513")
	//if err != nil {
	//	return err
	//}
	//defer c.Close()
	c := MilvusClient
	// 确保collection存在
	if err := EnsureCollection(c); err != nil {
		return err
	}
	_, err := c.Insert(context.Background(), "knowledge", "",
		entity.NewColumnFloatVector("embedding", len(vector), [][]float32{vector}),
		entity.NewColumnVarChar("content", []string{content}))
	return err
}
func Search(vector []float32) ([]string, error) {
	//c, err := client.NewGrpcClient(context.Background(), "10.125.138.119:32513")
	//if err != nil {
	//	return nil, err
	//}
	//defer c.Close()
	c := MilvusClient
	sp, err := entity.NewIndexFlatSearchParam()
	if err != nil {
		return nil, err
	}
	results, err := c.Search(
		context.Background(),
		"knowledge",         // collectionName
		[]string{},          // partitionNames
		"",                  // expr
		[]string{"content"}, // outputFields
		[]entity.Vector{entity.FloatVector(vector)}, // vectors ✅
		"embedding", // vectorField
		entity.L2,   // metricType
		3,           // topK
		sp,          // searchParam
	)
	if err != nil {
		return nil, err
	}
	var docs []string
	for _, resutl := range results {
		for _, field := range resutl.Fields {
			// 找到content字段
			if field.Name() == "content" {
				col, ok := field.(*entity.ColumnVarChar)
				if !ok {
					continue
				}
				docs = append(docs, col.Data()...)
			}
		}
	}
	return docs, nil
}
func SearchTopk(vector []float32, topk int) ([]string, error) {
	c := MilvusClient
	sp, err := entity.NewIndexFlatSearchParam()
	if err != nil {
		return nil, err
	}
	results, err := c.Search(context.Background(),
		"knowledge", []string{}, "", []string{"content"},
		[]entity.Vector{entity.FloatVector(vector)}, "embedding", entity.L2, topk, sp)
	if err != nil {
		return nil, err
	}
	var docs []string
	for _, resutl := range results {
		for _, field := range resutl.Fields {
			if col, ok := field.(*entity.ColumnVarChar); ok && field.Name() == "content" {
				docs = append(docs, col.Data()...)
			}
		}
	}
	return docs, nil
}
func EnsureCollection(c client.Client) error {
	ctx := context.Background()
	hasCollection, err := c.HasCollection(ctx, "knowledge")
	if err != nil {
		return err
	}
	if hasCollection {
		return nil
	}
	fmt.Println("🚀 Collection 不存在，自动创建")
	schema := &entity.Schema{
		CollectionName: "knowledge",
		Description:    "RAG knowledge base",
		AutoID:         true,
		Fields: []*entity.Field{
			{
				Name:       "id",
				DataType:   entity.FieldTypeInt64,
				PrimaryKey: true,
				AutoID:     true,
			},
			{
				Name:     "embedding",
				DataType: entity.FieldTypeFloatVector,
				TypeParams: map[string]string{
					"dim": "2048",
				},
			},
			{
				Name:     "content",
				DataType: entity.FieldTypeVarChar,
				TypeParams: map[string]string{
					"max_length": "65535",
				},
			},
		},
	}
	if err = c.CreateCollection(ctx, schema, 2); err != nil {
		return err
	}
	// 创建索引（非常重要）
	if err = CreateIndex(c); err != nil {
		return err
	}
	// load collection(必须)
	return c.LoadCollection(ctx, "knowledge", false)
}
func CreateIndex(c client.Client) error {
	ctx := context.Background()
	idx, err := entity.NewIndexHNSW(
		entity.L2,
		8,  //M
		64, //efConstruction
	)
	if err != nil {
		return err
	}
	return c.CreateIndex(ctx, "knowledge", "embedding", idx, false)
}
