package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client

func init() {
	Rdb = redis.NewClient(&redis.Options{
		Addr: "10.125.138.119:30950",
	})
}
func Get(key string) (string, error) {
	fmt.Println(key, "-----------")
	return Rdb.Get(context.Background(), key).Result()
}
func Set(key, value string) error {
	fmt.Println(key, value, "===========")
	return Rdb.Set(context.Background(), key, value, 7*24*time.Hour).Err()
}
