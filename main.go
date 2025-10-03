package main

import (
	"os"
)

func main() {
	project := os.Getenv("PROJECT_ID")
	if project == "" {
		panic("PROJECT_ID environment variable is not set")
	}

	// ctx := context.Background()

}
