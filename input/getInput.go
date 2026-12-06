package main

import (
	"fmt"
	"net/http"
	"io"
	"os"
	"log"
	"path/filepath"
)

func getInput(day int) (string, error) {

	// Create the URL
	url := fmt.Sprintf("https://adventofcode.com/2026/day/%d/input", day)

	// Creat the request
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
	
	wd, _ := os.Getwd()
	fileName := fmt.Sprintf("day%d.txt", day)
	path := filepath.Join(wd, "input", "inputFiles", fileName)
	err = os.WriteFile(path, []byte(output), 0644)
	if err != nil {
		log.Fatalf("Outputting to file %v", err)
	}
	return fmt.Sprintf("Output written to: %s", path), nil
}
