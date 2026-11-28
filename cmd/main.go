package main

import (
	"llm-inference-proxy-cache/internal/proxy"
	"log"
	"net/http"
	"time"
)

func main() {
	provider_map, err := proxy.NewProviderMap()
	if err != nil {
		return
	}
	proxy, err := proxy.NewProxy(provider_map)

	if err != nil {
		// fmt.Errorf("Error creating reverse proxy upon entry: %w", err)
	}

	s := &http.Server{
		Addr:           ":8080",
		Handler:        proxy,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// log.Printf("proxy listening on %s -> forwarding to %s", *addr, upstreamURL)

	log.Fatal(s.ListenAndServe())
}
