package config

import (
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

var amqpQueue amqp.Queue
var onceQueue sync.Once

func GetQueue() amqp.Queue {
	onceQueue.Do(func() {
		if GetChannel() == nil {
			panic("Channel is nil, cannot create Queue")
		}
		
		var err error
		amqpQueue, err = GetChannel().QueueDeclare(
			"market_data_queue",
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			panic(err)
		}
	})
	return amqpQueue
}