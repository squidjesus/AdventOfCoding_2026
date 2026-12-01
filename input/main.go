package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"time"
	"log"
	"os"
)

func main() {
	godotenv.Load()	
	fmt.Println("Getting today's Input")
	
	// Leave as-is if you're getting today's input
	i, err := getInput(time.Now().Day())

	// Un-comment and use this (update the day #) to get another day's input
	//i, err := getInput(1)

	if err != nil {
		log.Fatalf("Problem getting input: %v", err)
		os.Exit(1)
	}
	fmt.Println(i)
}
