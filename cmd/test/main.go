package main

import (
	"awesomeProject1/internal/repository"
	"awesomeProject1/pkg/redis"
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.DebugMode)
	rClient, err := redis.NewClient("")
	if err != nil {
		panic(err)
	}
	urlStorage := repository.NewURLStorage(rClient)
	_, err = urlStorage.StoreURL(context.Background(), "test", "https://www.google.com", 604800*time.Second)
	if err != nil {
		panic(err)
	}
	url, err := urlStorage.GetURL(context.Background(), "test")
	if err != nil {
		panic(err)
	}
	log.Println(url)
}
