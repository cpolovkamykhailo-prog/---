package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

const (
	amqpURL   = "amqp://guest:guest@localhost:5672/"
	queueName = "video_tasks"
)

func main() {
	log.Printf("[PRODUCER] Connecting to RabbitMQ at %s...", amqpURL)
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to open a channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to declare queue %q: %v", queueName, err)
	}

	task := model.VideoTask{
		ID:         uuid.New(),
		Filename:   "keynote.mp4",
		Resolution: "1080p",
		CreatedAt:  time.Now(),
	}

	body, err := json.Marshal(task)
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to marshal task: %v", err)
	}

	err = ch.Publish("", q.Name, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to publish message: %v", err)
	}

	log.Printf("[PRODUCER] Published task ID=%s Filename=%q Resolution=%q", task.ID, task.Filename, task.Resolution)
}
