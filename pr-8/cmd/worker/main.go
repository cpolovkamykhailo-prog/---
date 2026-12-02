package main

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

const (
	amqpURL   = "amqp://guest:guest@localhost:5672/"
	queueName = "video_tasks"
)

func main() {
	log.Printf("[WORKER] Connecting to RabbitMQ at %s...", amqpURL)
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("[WORKER] Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[WORKER] Failed to open a channel: %v", err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		log.Fatalf("[WORKER] Failed to declare queue %q: %v", queueName, err)
	}

	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("[WORKER] Failed to register consumer: %v", err)
	}

	log.Println("[WORKER] Waiting for messages. To exit press CTRL+C")

	for msg := range msgs {
		var task model.VideoTask
		if err := json.Unmarshal(msg.Body, &task); err != nil {
			log.Printf("[WORKER] [ERROR] Unmarshaling failed: %v", err)
			msg.Ack(false)
			continue
		}

		log.Printf("[WORKER] Received task ID=%s Filename=%q Resolution=%q", task.ID, task.Filename, task.Resolution)
		log.Printf("[WORKER] [DONE] Task ID=%s processed successfully -> Sending ACK", task.ID)
		msg.Ack(false)
	}
}
