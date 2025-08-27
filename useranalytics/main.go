package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"golang.org/x/net/websocket"
)

type User struct {
	UserName string `json:"userName"`
	UserId   string `json:"userId"`
	Email    string `json:"email"`
}

var reader *kafka.Reader

func userRegistrationStreamHandler(ws *websocket.Conn) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for t := range ticker.C {
		fmt.Println("time::", t.UTC().String())
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Println("Could not read from messages:", err)
		}
		fmt.Printf("Consumed message: key=%s value=%s (offset=%d)\n",
			string(msg.Key), string(msg.Value), msg.Offset)

		if err := websocket.Message.Send(ws, string(msg.Value)); err != nil {
			log.Println("Could not send:", err)
		}
	}
}
func main() {
	broker := "localhost:9092"
	topic := "user-ingest"
	groupID := "user-analytics"

	reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{broker},
		GroupID:   groupID,
		Topic:     topic,
		Partition: 0,    // if no group, you can directly consume partition
		MinBytes:  1,    // minimum fetch size
		MaxBytes:  10e6, // maximum fetch size
	})
	defer reader.Close()

	//setup websocket

	r := gin.Default()
	r.GET("/ws", func(ctx *gin.Context) {
		handler := websocket.Handler(userRegistrationStreamHandler)
		handler.ServeHTTP(ctx.Writer, ctx.Request)
	})
	fmt.Println("user analytics started!....")
	r.Run(":8123")
}
