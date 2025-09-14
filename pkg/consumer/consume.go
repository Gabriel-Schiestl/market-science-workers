package consumer

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Consume(channel *amqp.Channel, queue amqp.Queue) {
	msgs, err := channel.Consume(
		queue.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	for msg := range msgs {
		log.Printf("Received a message: %s", msg.Body)
	}
}