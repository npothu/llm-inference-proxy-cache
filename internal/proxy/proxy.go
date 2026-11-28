package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

type Proxy struct {
	providers map[string]*url.URL
	rp        *httputil.ReverseProxy
}

func NewProxy(providers map[string]*url.URL) (Proxy, error) {
	var proxy Proxy
	proxy.providers = providers
	transport := http.DefaultTransport.(*http.Transport).Clone()

	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			path := pr.In.URL.Path
			path = strings.TrimPrefix(path, "/")
			prefix, suffix, s := strings.Cut(path, "/")
			if s == false {
				// return nil fmt.Errorf("Invalid path provided by client: %q", path)
			}
			pr.Out.URL.Path = "/" + suffix
			pr.Out.URL.RawPath = ""
			pr.SetURL(providers[prefix])
		},
		Transport: transport,
	}

	proxy.rp = rp

	return proxy, nil

}

func (p Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.rp.ServeHTTP(w, r)
}
