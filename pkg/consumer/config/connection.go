package config

import (
	"fmt"
	"sync"

	"github.com/Gabriel-Schiestl/market-science-workers/pkg/utils"
	amqp "github.com/rabbitmq/amqp091-go"
)

var amqpConn *amqp.Connection
var once sync.Once

func GetConn() *amqp.Connection {
	once.Do(func() {
		var err error
		amqpConn, err = amqp.Dial(fmt.Sprintf("amqp://%s:%s@%s/",
			utils.GetEnv("AMQP_USER", "guest"),
			utils.GetEnv("AMQP_PASSWORD", "guest"),
			utils.GetEnv("AMQP_URL", "localhost:5672"),
		))
		if err != nil {
			panic(err)
		}
	})
	return amqpConn
}

func CloseConn() {
	if amqpConn != nil {
		amqpConn.Close()
	}
}