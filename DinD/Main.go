package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/streadway/amqp"
)

type TrieNode struct {
	Children    map[rune]*TrieNode  `json:"children"`
	IsEndOfWord bool                `json:"is_end_of_word"`
	Metadata    map[string][]string `json:"metadata"`
}

type Trie struct {
	Root *TrieNode
}

func NewTrie() *Trie {
	return &Trie{
		Root: &TrieNode{
			Children: make(map[rune]*TrieNode),
			Metadata: map[string][]string{
				"meanings": {},
				"antonyms": {},
			},
		},
	}
}

func (t *Trie) Insert(word string, metadata map[string][]string) {
	node := t.Root
	for _, char := range word {
		if node.Children[char] == nil {
			node.Children[char] = &TrieNode{
				Children: make(map[rune]*TrieNode),
				Metadata: map[string][]string{
					"meanings": {},
					"antonyms": {},
				},
			}
		}
		node = node.Children[char]
	}
	node.IsEndOfWord = true
	node.Metadata = metadata
}

func (t *Trie) Search(word string) (map[string][]string, bool) {
	node := t.Root
	for _, char := range word {
		if node.Children[char] == nil {
			return nil, false
		}
		node = node.Children[char]
	}
	if node.IsEndOfWord {
		return node.Metadata, true
	}
	return nil, false
}

func (t *Trie) StartsWith(prefix string) []map[string]interface{} {
	node := t.Root
	for _, char := range prefix {
		if node.Children[char] == nil {
			return nil
		}
		node = node.Children[char]
	}

	return collectWords(node, prefix)
}

const (
	rabbitMQURL      = "amqp://guest:guest@rabbitmq:5672/"
	queueName        = "text_queue"
	workerPoolSize   = 5
	retryInterval    = 5 * time.Second // Wait 5 seconds between retries
	maxRetryAttempts = 0               // Set to 0 for infinite retries
)

func collectWords(node *TrieNode, prefix string) []map[string]interface{} {
	var results []map[string]interface{}

	if node.IsEndOfWord {
		results = append(results, map[string]interface{}{
			"word":     prefix,
			"metadata": node.Metadata,
		})
	}

	for char, child := range node.Children {
		results = append(results, collectWords(child, prefix+string(char))...)
	}
	return results
}

func (t *Trie) Serialize() ([]byte, error) {
	return json.Marshal(t.Root)
}

func DeserializeTrie(data []byte) (*Trie, error) {
	rootNode := &TrieNode{}
	err := json.Unmarshal(data, rootNode)
	if err != nil {
		return nil, err
	}
	return &Trie{Root: rootNode}, nil
}

func loadDataFromCSV(filePath string, trie *Trie) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if len(record) < 2 {
			continue
		}

		word := strings.TrimSpace(record[0])
		meanings := []string{}
		antonyms := []string{}

		re := regexp.MustCompile("\\d+\\s+([^\\d]+)")
		matches := re.FindAllStringSubmatch(record[1], -1)

		if len(matches) == 0 {
			// Fallback logic if no matches
			meaningsRaw := strings.Split(record[1], "&")
			meanings = strings.Split(meaningsRaw[0], ",")
			if len(meaningsRaw) > 1 {
				antonyms = strings.Split(meaningsRaw[1], ",")
			}
		} else {
			for _, match := range matches {
				meaningsRaw := strings.Split(match[1], "&")
				for _, meaning := range strings.Split(meaningsRaw[0], ",") {
					meanings = append(meanings, meaning)
				}
				if len(meaningsRaw) > 1 {
					for _, antonym := range strings.Split(meaningsRaw[1], ",") {
						antonyms = append(antonyms, antonym)
					}
				}
			}
		}

		metadata := map[string][]string{
			"meanings": meanings,
			"antonyms": antonyms,
		}

		trie.Insert(word, metadata)
	}

	return nil
}

type WordRequest struct {
	Word     string   `json:"word"`
	Meanings []string `json:"meanings"`
	Antonyms []string `json:"antonyms"`
}

func readRootHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Welcome to the Gin Dictionary (No DB)",
	})
}

func searchWordHandler(c *gin.Context) {
	word := c.Param("word")
	metadata, found := globalTrie.Search(word)
	if !found {
		c.JSON(404, gin.H{"detail": "Word not found"})
		return
	}
	c.JSON(200, metadata)
}

func prefixSearchHandler(c *gin.Context) {
	prefix := c.Param("prefix")
	results := globalTrie.StartsWith(prefix)
	if len(results) == 0 {
		c.JSON(404, gin.H{"detail": "No words found with the given prefix"})
		return
	}
	c.JSON(200, results)
}

func addWordHandler(c *gin.Context) {
	var req WordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	word := req.Word
	meanings := req.Meanings
	antonyms := req.Antonyms

	metadata := map[string][]string{
		"meanings": meanings,
		"antonyms": antonyms,
	}

	globalTrie.Insert(word, metadata)

	data, serErr := globalTrie.Serialize()
	if serErr != nil {
		c.JSON(500, gin.H{"error": "Failed to serialize Trie"})
		return
	}

	if writeErr := os.WriteFile("trie_data.json", data, 0644); writeErr != nil {
		c.JSON(500, gin.H{"error": "Failed to write Trie data to JSON"})
		return
	}

	c.JSON(200, gin.H{"message": fmt.Sprintf("Word '%s' added successfully", word)})
}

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

func sendResultsToRabbitMQ(ch *amqp.Channel, results []TokenMeaning) {
	body, err := json.Marshal(results)
	fmt.Printf("kire body mn: %", body)
	if err != nil {
		log.Printf("Failed to marshal results: %v", err)
		return
	}

	err = ch.Publish(
		"",               // exchange
		"meanings_queue", // routing key
		false,            // mandatory
		false,            // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		log.Printf("Failed to publish results: %v", err)
	}
}

func calculateWorkerCount(queueLength int) int {
	// Scale workers based on queue length
	desiredWorkers := int(math.Ceil(float64(queueLength) / 10.0)) // Example scaling logic
	if desiredWorkers < minWorkers {
		desiredWorkers = minWorkers
	} else if desiredWorkers > maxWorkers {
		desiredWorkers = maxWorkers
	}
	return desiredWorkers
}

type TokenMeaning struct {
	Token   string   `json:"token"`
	Meaning []string `json:"meaning"`
}

func processText(text string) []TokenMeaning {
	// Tokenize the text
	tokens := Tokenize(text)
	//fmt.Print(text)
	// Filter out Persian prepositions
	tokens = FilterPersianPrepositions(tokens)
	//fmt.Printf("Tokens: %s", tokens[0].Word)
	// Prepare the result
	var tokenMeanings []TokenMeaning
	for _, token := range tokens {
		// Use the token.Word field for Trie search
		if meanings, found := globalTrie.Search(token.Word); found {
			tokenMeanings = append(tokenMeanings, TokenMeaning{
				Token:   token.Word,
				Meaning: meanings["meanings"],
			})
			fmt.Printf("kire man%s", meanings["meanings"][0])
		}
		fmt.Printf("KIRRRRRRRRRRRRRRRR %s\n", token.Word)
	}
	return tokenMeanings
}

func worker(id int) {
	// defer wg2.Done()

	for job := range jobQueue {
		log.Printf("Worker %d processing job: %s", id, job)
		resultQueue <- processText(job)
	}
}

func adjustWorkers() {
	for {
		time.Sleep(adjustmentPeriod)

		// Check queue length to determine the number of workers needed
		queueLength := len(jobQueue)

		// Calculate the desired number of workers
		desiredWorkers := calculateWorkerCount(queueLength)
		if desiredWorkers != currentWorkers {
			if desiredWorkers > currentWorkers {
				// Add more workers
				diff := desiredWorkers - currentWorkers
				for i := 0; i < diff; i++ {
					go worker(currentWorkers + i)
				}
			} else if desiredWorkers < currentWorkers {
				// Reduce workers (this requires signaling workers to stop gracefully)
				diff := currentWorkers - desiredWorkers
				for i := 0; i < diff; i++ {
					log.Printf("Stopping worker %d", currentWorkers-i-1)
				}
			}
			currentWorkers = desiredWorkers
			log.Printf("Adjusted worker pool to %d workers", currentWorkers)
		}
	}
}
func waitForQueue(ch *amqp.Channel) {
	attempts := 0

	for {
		_, err := ch.QueueDeclarePassive(
			queueName, // Queue name
			true,      // Durable
			false,     // Delete when unused
			false,     // Exclusive
			false,     // No-wait
			nil,       // Arguments
		)
		if err == nil {
			log.Printf("Queue '%s' is available!", queueName)
			return
		}

		attempts++
		log.Printf("Queue '%s' not available (attempt %d): %v", queueName, attempts, err)

		// Check if max retries are defined and exceeded
		if maxRetryAttempts > 0 && attempts >= maxRetryAttempts {
			log.Fatalf("Failed to declare queue '%s' after %d attempts: %v", queueName, attempts, err)
		}

		time.Sleep(retryInterval)
	}
}

type Message struct {
	Text string `json:"text"`
}

func main() {
	if _, err := os.Stat("trie_data.json"); err == nil {
		data, readErr := os.ReadFile("trie_data.json")
		if readErr != nil {
			fmt.Println("KIRAAMMMMMMMM TO TRIE\n")
			panic("Failed to read trie_data.json: " + readErr.Error())
		}
		trie, deserErr := DeserializeTrie(data)
		if deserErr != nil {
			panic("Failed to deserialize trie_data.json: " + deserErr.Error())
		}
		globalTrie = trie
	} else {
		csvErr := loadDataFromCSV("words.csv", globalTrie)
		if csvErr != nil && !errors.Is(csvErr, os.ErrNotExist) {
			fmt.Println("KIRAAMMMMMMMM TO CSV\n")
			fmt.Println("Warning: Failed to load CSV (words.csv) -", csvErr)
		}
		data, serErr := globalTrie.Serialize()
		if serErr == nil {
			_ = os.WriteFile("trie_data.json", data, 0644)
		}
	}

	//r := gin.Default()
	//r.GET("/", readRootHandler)
	//r.GET("/search/:word", searchWordHandler)
	//r.GET("/prefix/:prefix", prefixSearchHandler)
	//r.POST("/add", addWordHandler)
	//
	//r.Run(":8000")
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
	// waitForQueue(ch)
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
			fmt.Printf("KOOOOOOOOOOOOON %s\n", result)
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
