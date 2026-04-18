package milvus

import (
	"context"
	"fmt"
	"go-rag/config"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
)

var MilvusClient client.Client

func init() {
	c := config.Init()
	milvusClient, err := client.NewGrpcClient(context.Background(), c.Milvus.Addr)
	if err != nil {
		fmt.Println("init client failed", err)
		panic(err)
	}
	MilvusClient = milvusClient
}
