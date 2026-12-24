package main

import (
	"context"
	"fmt"
	"os"

	"github.com/EvtushenkoN/golang-demo/internal/adapters/gdocs"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/indexfile"
	"github.com/EvtushenkoN/golang-demo/internal/adapters/voyage"
	"github.com/EvtushenkoN/golang-demo/internal/knowledge"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting google doc import")
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file: %w", err)
	}
	ctx := context.Background()

	fmt.Println("Creating reader")
	reader, err := gdocs.NewReader(ctx)
	if err != nil {
		fmt.Println("Reader loading failed: %w", err)
		return
	}

	fmt.Println("Importing gdoc")
	doc, err := reader.Read(ctx, os.Getenv("GDOC_ID"))
	if err != nil {
		fmt.Println("Gdoc importing failed: %w", err)
		return
	}

	fmt.Println("Parsing gdoc - splitting")

	chunks, err := knowledge.Split(doc, 4000)
	if err != nil {
		fmt.Println("Splitting failed: %w", err)
		return
	}

	fmt.Println("Parsing gdoc - embedding")
	emb := voyage.NewClient(os.Getenv("VOYAGE_API_KEY"), voyage.Config{})

	index, err := knowledge.Build(ctx, chunks, emb, doc.Title)

	if err != nil {
		fmt.Println("Building embedded index failed: %w", err)
		return
	}

	fmt.Println("Saving index")
	err = indexfile.Save(os.Getenv("INDEX_PATH"), index)
	if err != nil {
		fmt.Println("Saving index failed: %w", err)
	}
}
