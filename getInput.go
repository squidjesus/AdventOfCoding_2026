package main

import (
	"fmt"
	"net/http"
	"io"
	"os"
	"log"
)

func getInput(day int) (string, error) {
	url := fmt.Sprintf("https://adventofcode.com/2026/day/%d/input", day)
	req, _ := http.NewRequest("GET", url, nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: os.Getenv("AOC_SESSION")})
	req.Header.Set("User-Agent", "://github.com by squidjesus")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	output := fmt.Sprintln(string(body))
	
	filePath := fmt.Sprintf("./inputs/day%d.txt", day)
	err = os.WriteFile(filePath, []byte(output), 0644)
	if err != nil {
		log.Fatalf("Outputting to file %v", err)
		return "", err
	}
	return fmt.Sprintf("Output written to: %s", filePath), nil
}
