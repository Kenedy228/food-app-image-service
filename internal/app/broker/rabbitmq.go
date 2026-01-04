package broker

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/Kenedy228/food-app-image-service/pkg/consts"
	amqp "github.com/rabbitmq/amqp091-go"
)

func NewRabbitMQConnection(username, password, host string, port int) (*amqp.Connection, error) {
	dsn := fmt.Sprintf("amqp://%s:%s@%s:%d/", username, password, host, port)
	return amqp.Dial(dsn)
}

func DeclareExchange(ch *amqp.Channel, exchangeName, exchangeKind string) error {
	return ch.ExchangeDeclare(
		exchangeName,
		exchangeKind,
		true,
		false,
		false,
		false,
		nil,
	)
}

func DeclareAndBindQueue(ch *amqp.Channel, exchangeName, queueName, routingKey string) (amqp.Queue, error) {
	queue, err := ch.QueueDeclare(
		queueName,
		false,
		true,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange": "image_dlx",
		},
	)

	if err != nil {
		return queue, err
	}

	err = ch.QueueBind(
		queue.Name,
		routingKey,
		exchangeName,
		false,
		nil,
	)

	return queue, err
}

func SubscribeJSON[T any](ch *amqp.Channel, queue amqp.Queue, handler func(T) consts.Acktype) error {
	msgs, err := ch.Consume(
		queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return err
	}

	go func() {
		for msg := range msgs {
			log.Printf(" [*] Received a message. Queue name: %s\n", queue.Name)

			var req T
			err := json.Unmarshal(msg.Body, &req)

			if err != nil {
				log.Printf("%s : %s\n", err, "Cannot unmarshal payload")
				msg.Nack(false, false)
			}

			ackType := handler(req)

			switch ackType {
			case consts.Ack:
				msg.Ack(false)
			case consts.NackDiscard:
				msg.Nack(false, false)
			case consts.NackRequeue:
				msg.Nack(false, true)
			}

			log.Println("[*] Message processed successfully")
		}
	}()

	return nil
}
