package main

import (
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"maximal/transaction-management/internal/fail"
	"maximal/transaction-management/internal/topic"
)

func main() {
	parseEnv()
	connectDatabase()
	defer closeDatabase()

	conn, err := amqp.Dial(fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		config.Rabbit.Username,
		config.Rabbit.Password,
		config.Rabbit.Host,
		config.Rabbit.Port,
	))
	fail.FailOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	fail.FailOnError(err, "Failed to open a channel")
	defer ch.Close()

	err = ch.ExchangeDeclare(
		"transactions", // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	fail.FailOnError(err, "Failed to declare an exchange")

	q, err := ch.QueueDeclare(
		"",    // name
		false, // durable
		false, // delete when unused
		true,  // exclusive
		false, // no-wait
		nil,   // arguments
	)
	fail.FailOnError(err, "Failed to declare a queue")

	routingKey := "users.*.transactions"
	log.Printf(
		"Binding queue `%s` to exchange `%s` with routing key `%s`",
		q.Name,
		"transactions",
		routingKey,
	)
	err = ch.QueueBind(
		q.Name,         // queue name
		routingKey,     // routing key
		"transactions", // exchange
		false,
		nil,
	)
	fail.FailOnError(err, "Failed to bind a queue")

	messages, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto ack
		false,  // exclusive
		false,  // no local
		false,  // no wait
		nil,    // args
	)
	fail.FailOnError(err, "Failed to register a consumer")

	bodies := make(chan topic.TopicBody, 10)

	go func() {
		for d := range messages {
			//log.Printf("%s <- %s", d.RoutingKey, d.Body)
			var body topic.TopicBody
			err := json.Unmarshal(d.Body, &body)
			if err == nil {
				//
				bodies <- body
			}
		}
		close(bodies)
	}()

	go func() {
		for body := range bodies {
			go processBody(body)
		}
	}()

	forever := make(chan struct{})
	log.Printf("[*] Waiting for logs. To exit press CTRL+C")
	<-forever
}
