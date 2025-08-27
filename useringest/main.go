package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/ksuid"
)

type User struct {
	UserName string `json:"userName"`
	UserId   string `json:"userId"`
	Email    string `json:"email"`
}

func main() {
	//broker
	broker := "localhost:9092"
	topic := "user-ingest"

	//create writer (producer)
	writer := kafka.NewWriter(
		kafka.WriterConfig{
			Brokers:  []string{broker},
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	)
	defer writer.Close()

	r := gin.Default()
	r.POST("/register", func(ctx *gin.Context) {
		var user User
		if err := ctx.ShouldBind(&user); err != nil {
			ctx.JSON(400, gin.H{
				"status":  "error",
				"message": "invalid input",
			})
			return
		}
		user.UserId = ksuid.New().String()
		byteData, marshErr := json.Marshal(user)
		if marshErr != nil {
			log.Println(marshErr.Error())
			ctx.JSON(500, gin.H{
				"status":  "error",
				"message": "internal server error",
			})
			return
		}
		msg := kafka.Message{
			Key:   []byte(user.UserId),
			Value: byteData,
		}
		err := writer.WriteMessages(context.Background(), msg)
		if err != nil {
			log.Println(err.Error())
			ctx.JSON(500, gin.H{
				"status":  "error",
				"message": "internal server error",
			})
			return
		} else {
			ctx.JSON(200, gin.H{
				"status":  "success",
				"message": "user registered successfully",
			})
		}
	})
	r.Run(":8124")
}
