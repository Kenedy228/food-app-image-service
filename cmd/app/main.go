package main

import (
	"fmt"
	"log"

	"github.com/Kenedy228/food-app-image-service/internal/app/broker"
	"github.com/Kenedy228/food-app-image-service/internal/app/handler"
	"github.com/Kenedy228/food-app-image-service/internal/app/resizer"
	storage "github.com/Kenedy228/food-app-image-service/internal/app/s3"
	"github.com/Kenedy228/food-app-image-service/pkg/consts"
	"github.com/Kenedy228/food-app-image-service/pkg/envloader"
	"github.com/joho/godotenv"
)

const pathToEnv = ".env"

func main() {
	err := godotenv.Load(pathToEnv)
	failOnError(err, "Failed to load env file")

	storageHost := envloader.GetEnvAsString("MINIO_HOST", "localhost")
	storageUsername := envloader.GetEnvAsString("MINIO_USERNAME", "minioadmin")
	storagePassword := envloader.GetEnvAsString("MINIO_PASSWORD", "minioadmin")
	storagePort := envloader.GetEnvAsInt("MINIO_PORT", 9000)
	storageUseSSL := envloader.GetEnvAsBool("MINIO_USE_SSL", false)

	publicBucket := envloader.GetEnvAsString("MINIO_PUBLIC_BUCKET_NAME", "")
	privateBucket := envloader.GetEnvAsString("MINIO_PRIVATE_BUCKET_NAME", "")

	s3, err := storage.NewMinioStorage(
		fmt.Sprintf("%s:%d", storageHost, storagePort),
		storageUsername,
		storagePassword,
		storageUseSSL,
	)
	failOnError(err, "Failed to connect to minio")

	s3.EnsureBucketExists(privateBucket)
	s3.EnsureBucketExists(publicBucket)

	imageResizer := resizer.NewImageResizer()

	brokerUsername := envloader.GetEnvAsString("RABBITMQ_USERNAME", "guest")
	brokerPassword := envloader.GetEnvAsString("RABBITMQ_PASSWORD", "guest")
	brokerHost := envloader.GetEnvAsString("RABBITMQ_HOST", "localhost")
	brokerPort := envloader.GetEnvAsInt("RABBITMQ_PORT", 5672)

	conn, err := broker.NewRabbitMQConnection(
		brokerUsername,
		brokerPassword,
		brokerHost,
		brokerPort,
	)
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

	err = broker.DeclareExchange(ch, consts.ImageDirectExchangeName, consts.DirectExchangeType)
	failOnError(err, fmt.Sprintf("Failed to declare exchange %s", consts.ImageDirectExchangeName))

	convertQueue, err := broker.DeclareAndBindQueue(ch, consts.ImageDirectExchangeName, consts.ConvertImageQueueName, consts.ConvertImageRoutingKey)
	failOnError(err, fmt.Sprintf("Failed to declare a queue %s", consts.ConvertImageQueueName))

	err = broker.SubscribeJSON(ch, convertQueue, handler.HandlerImageConvert(s3, publicBucket, privateBucket, imageResizer))
	failOnError(err, fmt.Sprintf("Failed to subscribe on a queue %s", consts.ConvertImageQueueName))

	forever := make(chan struct{})

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", err, msg)
	}
}
