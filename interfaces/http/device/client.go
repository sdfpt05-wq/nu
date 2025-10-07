package device

import "net/http"

type IClient interface {
	Get(url string) (*http.Response, error)
	Post(url string, request []byte, r *http.Request) (*http.Response, error)
}
