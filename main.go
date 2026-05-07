package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	duration time.Duration
	success  bool
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func getToken(baseURL, email, password string) (string, error) {
	loginData := LoginRequest{Email: email, Password: password}
	body, _ := json.Marshal(loginData)

	resp, err := http.Post(
		baseURL+"/api/users/login",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("login failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("login failed with status: %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	var loginResp LoginResponse
	json.Unmarshal(respBody, &loginResp)

	return loginResp.Token, nil
}

func sendRequest(url, token string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	req, _ := http.NewRequest("GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil || resp.StatusCode >= 400 {
		results <- Result{duration: duration, success: false}
		return
	}
	defer resp.Body.Close()
	results <- Result{duration: duration, success: true}
}

func main() {
	baseURL := flag.String("base", "http://localhost:8080", "Base URL")
	path := flag.String("path", "/api/users", "Request path")
	concurrent := flag.Int("c", 100, "Number of concurrent users")
	total := flag.Int("n", 100000, "Total number of requests")
	email := flag.String("email", "alice@example.com", "Login email")
	password := flag.String("password", "password123", "Login password")
	flag.Parse()

	url := *baseURL + *path

	fmt.Println("========================================")
	fmt.Printf("Target URL:     %s\n", url)
	fmt.Printf("Concurrent:     %d users\n", *concurrent)
	fmt.Printf("Total requests: %d\n", *total)
	fmt.Println("========================================")

	// Get token
	fmt.Println("Logging in...")
	token, err := getToken(*baseURL, *email, *password)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println("Login successful, token acquired.")
	fmt.Println("Running...")

	// Benchmark
	results := make(chan Result, *total)
	sem := make(chan struct{}, *concurrent)

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < *total; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			sendRequest(url, token, results, &wg)
		}()
	}

	wg.Wait()
	close(results)
	totalDuration := time.Since(start)

	// Step 3: Statistics
	var success, failed int
	var totalResponseTime time.Duration
	minResponse := time.Duration(1<<63 - 1)
	maxResponse := time.Duration(0)

	for r := range results {
		if r.success {
			success++
		} else {
			failed++
		}
		totalResponseTime += r.duration
		if r.duration < minResponse {
			minResponse = r.duration
		}
		if r.duration > maxResponse {
			maxResponse = r.duration
		}
	}

	avgResponse := totalResponseTime / time.Duration(*total)
	tps := float64(*total) / totalDuration.Seconds() // transactions per second

	fmt.Println("\nResults:")
	fmt.Println("----------------------------------------")
	fmt.Printf("Total Requests:   %d\n", *total)
	fmt.Printf("Success:          %d\n", success)
	fmt.Printf("Failed:           %d\n", failed)
	fmt.Printf("Duration:         %.2fs\n", totalDuration.Seconds())
	fmt.Printf("TPS:              %.2f\n", tps) // RPS（Requests Per Second）
	fmt.Printf("Avg Response:     %dms\n", avgResponse.Milliseconds())
	fmt.Printf("Min Response:     %dms\n", minResponse.Milliseconds())
	fmt.Printf("Max Response:     %dms\n", maxResponse.Milliseconds())
	fmt.Println("----------------------------------------")
}
