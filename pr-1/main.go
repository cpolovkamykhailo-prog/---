package main

import (
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

type Checker interface {
	Check(url string) CheckResult
}

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{client: &http.Client{Timeout: timeout}}
}

func (c *HTTPChecker) Check(url string) CheckResult {
	start := time.Now()
	resp, err := c.client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{URL: url, Duration: duration, Err: err}
	}
	defer resp.Body.Close()

	return CheckResult{URL: url, Status: resp.StatusCode, Duration: duration}
}

func printResult(r CheckResult) {
	if r.Err != nil {
		fmt.Printf("-> %s: Помилка (%v)\n", r.URL, r.Err)
		return
	}
	fmt.Printf("-> %s: Status %d (час: %v)\n", r.URL, r.Status, r.Duration.Round(time.Millisecond))
}

func main() {
	fmt.Println("=== HTTP URL Health Checker (Рівень 1: послідовний режим) ===")
	fmt.Println()

	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://httpbin.org/status/404",
		"https://invalid-fake-host-test.org",
	}

	checker := NewHTTPChecker(5 * time.Second)

	fmt.Println("[Послідовна перевірка адрес...]")
	start := time.Now()
	for _, url := range urls {
		printResult(checker.Check(url))
	}
	elapsed := time.Since(start)

	fmt.Println()
	fmt.Printf("Загальний час послідовного опитування: %v\n", elapsed.Round(time.Millisecond))
}
