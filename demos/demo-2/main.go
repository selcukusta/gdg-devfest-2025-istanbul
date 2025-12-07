package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// --- AYARLAR ---
const (
	TotalRecords  = 10_000_000
	BatchSize     = 1000
	WorkerCount   = 50
	MongoURI      = "mongodb://localhost:27017"
	DBName        = "prompt_market"
	CollName      = "prompts"
	PromptsCSVURL = "https://raw.githubusercontent.com/f/awesome-chatgpt-prompts/main/prompts.csv"
)

type PromptDB struct {
	Act        string    `bson:"act"`
	Model      string    `bson:"model"`
	Tags       []string  `bson:"tags"`
	PromptText string    `bson:"prompt_text"`
	TokenCount int       `bson:"token_count"`
	Likes      int       `bson:"likes"`
	CreatedAt  time.Time `bson:"created_at"`
}

type CsvPrompt struct {
	Act    string
	Prompt string
}

var (
	Models      = []string{"gpt-4", "gpt-4-turbo", "claude-3-opus", "gemini-1.5-pro", "llama-3-70b"}
	TagsList    = []string{"coding", "writing", "roleplay", "academic", "seo", "marketing", "fix", "debug", "creative"}
	RealPrompts []CsvPrompt
)

func main() {

	rand.Seed(time.Now().UnixNano())

	log.Println("'Awesome ChatGPT Prompts' fetching...")
	if err := loadPromptsFromGitHub(); err != nil {
		log.Printf("Error occurred (%v)! Fallback will be used...\n", err)
		loadFallbackPrompts()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOps := options.Client().ApplyURI(MongoURI).SetMinPoolSize(uint64(WorkerCount))
	client, err := mongo.Connect(ctx, clientOps)
	if err != nil {
		log.Fatal("MongoDB connection error!", err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("MongoDB ping error!", err)
	}

	coll := client.Database(DBName).Collection(CollName)
	coll.Drop(ctx)

	startTime := time.Now()

	var wg sync.WaitGroup
	jobs := make(chan int, TotalRecords/BatchSize)

	for w := 1; w <= WorkerCount; w++ {
		wg.Add(1)
		go worker(w, client, jobs, &wg)
	}

	totalBatches := TotalRecords / BatchSize
	for i := 0; i < totalBatches; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()

	duration := time.Since(startTime)
	log.Printf("COMPLETED!")
	log.Printf("Total records: %d", TotalRecords)
	log.Printf("Elapsed time: %v", duration)
	log.Printf("Avg: %.0f records/second", float64(TotalRecords)/duration.Seconds())
}

func worker(id int, client *mongo.Client, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	coll := client.Database(DBName).Collection(CollName)

	ctx := context.Background()

	for range jobs {
		var docs []interface{}

		for i := 0; i < BatchSize; i++ {
			docs = append(docs, generateRandomDoc())
		}

		opts := options.InsertMany().SetOrdered(false)
		_, err := coll.InsertMany(ctx, docs, opts)
		if err != nil {
			log.Printf("Worker %d error: %v", id, err)
		}
	}
}

func generateRandomDoc() PromptDB {
	basePrompt := RealPrompts[rand.Intn(len(RealPrompts))]
	heavyText := fmt.Sprintf("%s\n%s\n%s", basePrompt.Prompt, basePrompt.Prompt, basePrompt.Prompt)

	return PromptDB{
		Act:        basePrompt.Act,
		Model:      Models[rand.Intn(len(Models))],
		Tags:       []string{TagsList[rand.Intn(len(TagsList))], TagsList[rand.Intn(len(TagsList))]},
		PromptText: heavyText,
		TokenCount: len(heavyText) / 4,
		Likes:      rand.Intn(50000),
		CreatedAt:  time.Now().AddDate(0, 0, -rand.Intn(365)),
	}
}

func loadPromptsFromGitHub() error {
	resp, err := http.Get(PromptsCSVURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	reader := csv.NewReader(resp.Body)

	if _, err := reader.Read(); err != nil {
		return err
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		if len(record) >= 2 {
			RealPrompts = append(RealPrompts, CsvPrompt{
				Act:    record[0],
				Prompt: record[1],
			})
		}
	}
	return nil
}

func loadFallbackPrompts() {
	RealPrompts = []CsvPrompt{
		{"Linux Terminal", "I want you to act as a linux terminal. I will type commands and you will reply with what the terminal should show."},
		{"English Translator", "I want you to act as an English translator, spelling corrector and improver."},
		{"Interviewer", "I want you to act as an interviewer. I will be the candidate and you will ask me the interview questions for the position position."},
		{"Excel Sheet", "I want you to act as a text based excel. you'll only reply me the text-based 10 rows excel sheet with row numbers and cell letters as columns."},
		{"Advertiser", "I want you to act as an advertiser. You will create a campaign to promote a product or service of your choice."},
	}
}
