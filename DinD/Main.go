package main

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/streadway/amqp"
)

const (
	rabbitMQURL      = "amqp://guest:guest@rabbitmq:5672/"
	queueName        = "text_queue"
	workerPoolSize   = 5
	retryInterval    = 5 * time.Second // Wait 5 seconds between retries
	maxRetryAttempts = 0               // Set to 0 for infinite retries
)

//type WordRequest struct {
//	Word     string   `json:"word"`
//	Meanings []string `json:"meanings"`
//	Antonyms []string `json:"antonyms"`
//}

//func readRootHandler(c *gin.Context) {
//	c.JSON(200, gin.H{
//		"message": "Welcome to the Gin Dictionary (No DB)",
//	})
//}
//
//func searchWordHandler(c *gin.Context) {
//	word := c.Param("word")
//	metadata, found := globalTrie.Search(word)
//	if !found {
//		c.JSON(404, gin.H{"detail": "Word not found"})
//		return
//	}
//	c.JSON(200, metadata)
//}
//
//func prefixSearchHandler(c *gin.Context) {
//	prefix := c.Param("prefix")
//	results := globalTrie.StartsWith(prefix)
//	if len(results) == 0 {
//		c.JSON(404, gin.H{"detail": "No words found with the given prefix"})
//		return
//	}
//	c.JSON(200, results)
//}

var (
	globalTrie = NewTrie()
)

var (
	minWorkers       = 2
	maxWorkers       = 50
	currentWorkers   = minWorkers
	jobQueue         = make(chan string, 100)
	resultQueue      = make(chan []TokenMeaning, 100)
	adjustmentPeriod = 5 * time.Second
	wg               sync.WaitGroup
	// wg2              sync.WaitGroup
)

type TokenMeaning struct {
	Token   string   `json:"token"`
	Meaning []string `json:"meaning"`
}

func main() {
	loadData()
	// Setup RabbitMQ connection
	conn, err := amqp.Dial("amqp://guest@rabbitmq:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()
	waitForQueue(ch)
	msgs, err := ch.Consume(
		"text_queue", // queue name
		"",           // consumer tag
		true,         // auto-ack
		false,        // exclusive
		false,        // no-local
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	// Start worker pool with the initial number of workers
	for i := 0; i < currentWorkers; i++ {
		go worker(i)
	}

	// Adjust workers dynamically based on queue load
	go adjustWorkers()

	go func() {
		// Collect results and publish them back to RabbitMQ
		for result := range resultQueue {
			sendResultsToRabbitMQ(ch, result)
		}
	}()

	// Collect messages and add them to the job queue
	for d := range msgs {
		wg.Add(1)
		// wg2.Add(1)
		go func() {
			var message map[string]interface{}
			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				fmt.Println("Error unmarshaling JSON:", err)
				wg.Done()
				return
			}
			if text, ok := message["text"].(string); ok {
				fmt.Printf("KOSSSSSSSSSSSSSSSS %s\n", text)
				jobQueue <- text
			} else {
				fmt.Println("Key 'text' not found or not a string")
			}
			wg.Done()
		}()
	}
	wg.Wait()
	close(jobQueue)

	// // Wait for all jobs to complete
	// go func() {
	// 	wg2.Wait()
	// 	close(resultQueue)
	// }()
}
