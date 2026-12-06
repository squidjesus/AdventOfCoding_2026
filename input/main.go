package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"time"
	"log"
	"strconv"
	"os"
)

func main() {
	godotenv.Load()	

	// Use todays date as default if no args are passed
	day := time.Now().Day()
	
	// Validate 'day' arg
	if len(os.Args) > 2 {
		log.Fatalf("Expects one arg: int of todays date or less, up to 25")
		os.Exit(1)
	}

	if len(os.Args) == 2 {

		arg, err := strconv.Atoi(os.Args[1])
		if err != nil || arg > 25 || arg > time.Now().Day() {
			log.Fatalf("Expects one arg: int of todays date or less, up to 25")
			os.Exit(1)
		}

		day = arg
	}

	// Get input for (day)
	fmt.Println("Getting input for Dec ", day)
	i, err := getInput(day)
	
	if err != nil {
		log.Fatalf("Problem getting input: %v", err)
		os.Exit(1)
	}

	fmt.Println(i)
}
