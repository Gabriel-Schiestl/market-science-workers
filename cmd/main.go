package main

import (
	"fmt"

	"github.com/Gabriel-Schiestl/market-science-workers/pkg/consumer"
	"github.com/Gabriel-Schiestl/market-science-workers/pkg/consumer/config"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		fmt.Println("Warning: Error loading .env file:", err)
	}

	config.GetConn()
	defer config.CloseConn()

	channel := config.GetChannel()
	defer config.CloseChannel()

	consumer.Consume(channel, config.GetQueue())
}