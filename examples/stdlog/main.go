package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

const addr = ":8080"

func main() {
	log.SetFlags(0)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest)
	mux.HandleFunc("/error", handleError)

	log.Printf("msg=server started addr=%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("msg=server failed error=%v", err)
	}
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))

	duration := time.Since(start).Milliseconds()
	log.Printf(
		"msg=request handled method=%s path=%s status=%d duration_ms=%d request_id=%s",
		r.Method, r.URL.Path, http.StatusOK, duration, requestID,
	)
}

func handleError(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
	err := fmt.Errorf("simulated failure")

	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte("error"))

	duration := time.Since(start).Milliseconds()
	log.Printf(
		"msg=request failed method=%s path=%s status=%d duration_ms=%d request_id=%s error=%v",
		r.Method, r.URL.Path, http.StatusInternalServerError, duration, requestID, err,
	)
}
