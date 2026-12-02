package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"
)

type metrics struct {
	Time       string `json:"time"`
	Goroutines int    `json:"goroutines"`
	AllocKB    uint64 `json:"alloc_kb"`
}

func currentMetrics() metrics {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	return metrics{
		Time:       time.Now().Format(time.RFC3339),
		Goroutines: runtime.NumGoroutine(),
		AllocKB:    ms.Alloc / 1024,
	}
}

func metricsStreamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			log.Printf("[SSE] client %s disconnected, cleaning up", r.RemoteAddr)
			return
		case <-ticker.C:
			payload, err := json.Marshal(currentMetrics())
			if err != nil {
				log.Printf("[SSE] failed to marshal metrics: %v", err)
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/metrics/stream", metricsStreamHandler)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
