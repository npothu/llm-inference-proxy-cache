package proxy

import (
	"bytes"
	"io"
	"llm-inference-proxy-cache/internal/cache"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/cespare/xxhash/v2"
)

type CachingProxy struct {
	providers map[string]*url.URL
	rp        *httputil.ReverseProxy
	transport *http.Transport
	store     cache.Store
	client    *http.Client
}

func NewCachingProxy(providers map[string]*url.URL, transport http.RoundTripper, store cache.Store) (*CachingProxy, error) {

	proxy := &CachingProxy{
		providers: providers,
		store:     store,
		client:    &http.Client{Transport: transport}}

	proxy.rp = &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			path := pr.In.URL.Path
			baseURL, cleaned_path, _ := proxy.resolveProvider(path)
			pr.Out.URL.Path = cleaned_path
			pr.Out.URL.RawPath = ""
			pr.SetURL(baseURL)
		},
		Transport: transport,
	}

	return proxy, nil

}

func (proxy CachingProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// Only llm POST calls are cached
	if r.Method != http.MethodPost {
		proxy.rp.ServeHTTP(w, r)
		return
	}

	baseURL, cleanPath, ok := proxy.resolveProvider(r.URL.Path)

	if !ok {
		http.Error(w, `{"error": "unknown provider or invalid path"}`, http.StatusNotFound)
		return
	}

	// Build target URL: baseURL + cleanPath + original query string
	targetURL := baseURL.JoinPath(cleanPath)
	targetURL.RawQuery = r.URL.RawQuery

	proxy.handleCachedPost(w, r, targetURL.String())
}

func (p *CachingProxy) handleCachedPost(w http.ResponseWriter, r *http.Request, targetURL string) {

	h := xxhash.New()
	_, _ = h.WriteString(targetURL)
	_, _ = h.Write([]byte{0})
	bodyBytes, err := io.ReadAll(io.TeeReader(r.Body, h))
	r.Body.Close()

	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	key := h.Sum64()

	if entry, ok := p.store.Get(key); ok {
		p.writeCachedResponse(w, entry, "HIT")
		return
	}

	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		http.Error(w, "failed to create upstream request", http.StatusInternalServerError)
		return
	}

	upReq.Header = r.Header.Clone()
	response, err := p.client.Do(upReq)
	if err != nil {
		http.Error(w, `{"error":"upstream request failed"}`, http.StatusBadGateway)
	}

	defer r.Body.Close()

	respBody, err := io.ReadAll(response.Body)

	if err != nil {
		http.Error(w, `{"error":"failed to read upstream response"}`, http.StatusBadGateway)
		return
	}
	// Cleaning hop-by-hop headers

	cleanHeader := response.Header.Clone()
	cleanHeader.Del("Transfer-Encoding")
	cleanHeader.Del("Connection")
	cleanHeader.Del("Keep-Alive")

	entry := cache.CacheEntry{Status: cache.CacheStatusCode((response.StatusCode)), Header: cleanHeader, Body: respBody}

	cacheStatus := "BYPASS"

	if response.StatusCode >= 200 && response.StatusCode < 300 {
		p.store.Set(key, entry)
		cacheStatus = "MISS"
	}

	p.writeCachedResponse(w, entry, cacheStatus)

}

func (p *CachingProxy) writeCachedResponse(w http.ResponseWriter, entry cache.CacheEntry, cacheStatus string) {
	dest := w.Header()
	for k, vals := range entry.Header {
		for _, v := range vals {
			dest.Add(k, v)
		}
	}

	dest.Set("X-Cache", cacheStatus)
	w.WriteHeader(int(entry.Status))

	if _, err := w.Write(entry.Body); err != nil {
		log.Printf("error writing cached response body: %v", err)
	}
}

func (p *CachingProxy) resolveProvider(rawPath string) (*url.URL, string, bool) {
	trimmed := strings.TrimPrefix(rawPath, "/")
	prefix, suffix, ok := strings.Cut(trimmed, "/")
	if !ok {
		return nil, "", false
	}
	baseURL, exists := p.providers[prefix]
	if !exists {
		return nil, "", false
	}
	return baseURL, "/" + suffix, true
}
