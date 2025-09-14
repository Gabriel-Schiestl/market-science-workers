package config

import (
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

var amqpChannel *amqp.Channel
var onceChan sync.Once

func GetChannel() *amqp.Channel {
	onceChan.Do(func() {
		if GetConn() == nil {
			panic("Connection is nil, cannot create channel")
		}
		
		var err error
		amqpChannel, err = GetConn().Channel()
		if err != nil {
			panic(err)
		}
	})
	return amqpChannel
}

func CloseChannel() {
	if amqpChannel != nil {
		amqpChannel.Close()
	}
}