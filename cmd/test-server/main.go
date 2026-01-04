package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/Kenedy228/food-app-image-service/internal/app/dto"
	storage "github.com/Kenedy228/food-app-image-service/internal/app/s3"
	"github.com/Kenedy228/food-app-image-service/pkg/consts"
	amqp "github.com/rabbitmq/amqp091-go"
)

const privateBucket = "cdn-private"
const publicBucket = "cdn-minified"

func main() {
	s3, err := storage.NewMinioStorage("localhost:9000", "minioadmin", "minioadmin", false)
	failOnError(err, "Failed to connect to minio")

	s3.EnsureBucketExists(privateBucket)
	s3.EnsureBucketExists(publicBucket)

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to create a connection")

	defer func() {
		err := conn.Close()
		failOnError(err, "Failed to close connection")
	}()

	ch, err := conn.Channel()
	failOnError(err, "Failed to create a channel")

	defer func() {
		err := ch.Close()
		failOnError(err, "Failed to close channel")
	}()

	_, err = ch.QueueDeclare(
		consts.ConvertImageQueueName,
		false,
		true,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange": "image_dlx",
		},
	)
	failOnError(err, "Failed to declare a queue for convert image queue")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	fileName := "pizza_version1.png"

	req := &dto.ImageRequest{
		PathToFile: fileName,
		Width:      1440,
		Height:     1440,
		Quality:    100,
	}

	body, err := json.Marshal(&req)
	failOnError(err, "Failed to marshal image")

	err = ch.PublishWithContext(
		ctx,
		consts.ImageDirectExchangeName,
		consts.ConvertImageRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	failOnError(err, "Failed to publish message")
	log.Printf(" [x] Sent %s\n", body)
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", err, msg)
	}
}
