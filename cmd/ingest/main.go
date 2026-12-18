package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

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

	for _, s := range doc.Sections {
		fmt.Printf("%s[%d] %s (%d симв.)\n", strings.Repeat("  ", s.Level), s.Level, s.Header, utf8.RuneCountInString(s.Body))
	}
}
