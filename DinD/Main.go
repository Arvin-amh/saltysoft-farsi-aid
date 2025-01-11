package main

import (
	"sync"
	"time"
)

const (
	rabbitMQURL      = "amqp://guest:guest@rabbitmq:5672/"
	queueName        = "text_queue"
	workerPoolSize   = 5
	retryInterval    = 5 * time.Second // Wait 5 seconds between retries
	maxRetryAttempts = 0               // Set to 0 for infinite retries
)

//type WordRequest struct {
//  Word     string   `json:"word"`
//  Meanings []string `json:"meanings"`
//  Antonyms []string `json:"antonyms"`
//}

//func readRootHandler(c *gin.Context) {
//  c.JSON(200, gin.H{
//    "message": "Welcome to the Gin Dictionary (No DB)",
//  })
//}
//
//func searchWordHandler(c *gin.Context) {
//  word := c.Param("word")
//  metadata, found := globalTrie.Search(word)
//  if !found {
//    c.JSON(404, gin.H{"detail": "Word not found"})
//    return
//  }
//  c.JSON(200, metadata)
//}
//
//func prefixSearchHandler(c *gin.Context) {
//  prefix := c.Param("prefix")
//  results := globalTrie.StartsWith(prefix)
//  if len(results) == 0 {
//    c.JSON(404, gin.H{"detail": "No words found with the given prefix"})
//    return
//  }
//  c.JSON(200, results)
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
	conn := rabbitMQConnenction()
	defer conn.Close()

	runServer(conn)

	// // Wait for all jobs to complete
	// go func() {
	//   wg2.Wait()
	//   close(resultQueue)
	// }()
}
