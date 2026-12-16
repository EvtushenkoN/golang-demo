package main

import (
	"context"
	"fmt"
	"os"

	"github.com/EvtushenkoN/golang-demo/internal/gdocs"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file")
	}
	ctx := context.Background()

	r, err := gdocs.NewReader(ctx)
	if err != nil {
		fmt.Println("Error connecting to google: ", err)
	}

	doc, err := r.Read(ctx, os.Getenv("GDOC_ID"))

	fmt.Printf("Doc title: %s", doc.Title)
}
