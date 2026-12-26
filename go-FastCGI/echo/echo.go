/*

Windows

go mod init echo

go mod tidy

go build -ldflags "-s -w" -o echo.exe echo.go

.\echo.exe

Linux

go mod init echo

go mod tidy

go build -ldflags "-s -w" -o echo.exe echo.go

./echo.exe

*/

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/fcgi"
	"os"
)

type RequestInfo struct {
	Method        string              `json:"method"`
	RequestURI    string              `json:"request_uri"`
	Protocol      string              `json:"protocol"`
	Host          string              `json:"host"`
	RemoteAddr    string              `json:"remote_addr"`
	Path          string              `json:"path"`
	RawQuery      string              `json:"raw_query"`
	QueryParams   map[string][]string `json:"query_params"`
	Headers       map[string][]string `json:"headers"`
	ContentLength int64               `json:"content_length"`
	Body          string              `json:"body"`
	Environment   []string            `json:"environment,omitempty"`
}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	var bodyBytes []byte
	if r.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error reading body: "+err.Error(), http.StatusInternalServerError)
			return
		}
		r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}
	info := RequestInfo{
		Method:        r.Method,
		RequestURI:    r.RequestURI,
		Protocol:      r.Proto,
		Host:          r.Host,
		RemoteAddr:    r.RemoteAddr,
		Path:          r.URL.Path,
		RawQuery:      r.URL.RawQuery,
		QueryParams:   r.URL.Query(),
		Headers:       r.Header,
		ContentLength: r.ContentLength,
		Body:          string(bodyBytes),
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(info); err != nil {
		log.Printf("Failed to start TCP listener on: %v", err)
	}
}

func main() {
	addr := "127.0.0.1:9000"
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to start TCP listener on %s: %v", addr, err)
	}
	defer listener.Close()
	log.Printf("FastCGI Echo server running on %s...\n", addr)
	mux := http.NewServeMux()
	mux.HandleFunc("/", echoHandler)
	if err := fcgi.Serve(listener, mux); err != nil {
		log.Fatalf("Error in FastCGI server: %v", err)
		os.Exit(1)
	}
}
