package http

import (
	"encoding/json"
	"io/ioutil"
	"net/http"

	log "github.com/sirupsen/logrus"
)

type DoRequest interface {
	MakeRequest(cli *http.Client, httpRequest *http.Request) (*Response, error)
}

type Request struct{}

type Response struct {
	StatusCode int
	Data       []byte
}

func (r *Response) ParseFromJSON(v interface{}) error {
	return json.Unmarshal(r.Data, v)
}

func (r *Request) MakeRequest(cli *http.Client, httpRequest *http.Request) (*Response, error) {
	res := Response{}
	response, err := cli.Do(httpRequest)
	if err != nil {
		return nil, RequestingError{err: err}
	}

	defer CloseResponse(response)

	res.StatusCode = response.StatusCode

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return &res, BodyReadingError{err: err}
	}
	res.Data = body

	return &res, nil
}

func CloseResponse(r *http.Response) {
	err := r.Body.Close()
	if err != nil {
		log.Errorln("error closing response body", err)
	}
}
