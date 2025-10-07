package device

import (
	"bytes"
	"net/http"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/http/device"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	log "github.com/sirupsen/logrus"
)

const (
	// NovekUIDHeader NovekUIDHeader
	NovekUIDHeader = "X-Novek-ID"
	// NovekMaxLengthHeader NovekMaxLengthHeader
	NovekMaxLengthHeader = "X-Novek-Max-Length"
	// NovekBytesHeader NovekBytesHeader
	NovekBytesHeader = "X-Novek-Bytes"

	NoveKForceHeader = "X-Novek-Force"
)

var novekHeaders = []string{
	NovekUIDHeader,
	NovekBytesHeader,
	NovekMaxLengthHeader,
	NoveKForceHeader,
}

type client struct {
	httpCli     http.Client
	httpRequest cHttp.DoRequest
}

func NewClient(httpCli http.Client, httpRequest cHttp.DoRequest) device.IClient {
	return client{
		httpCli:     httpCli,
		httpRequest: httpRequest,
	}
}

func doRequest(req *http.Request) (res *http.Response, err error) {
	// NOTE: You are responsible for closing the response body.
	// Not doing so will cause a resource leak.
	client := http.Client{}
	return client.Do(req)
}

// Get Makes a get request to the given url. You are responsible for closing the response body.
func (c client) Get(url string) (*http.Response, error) {
	log.Infof("Sending request to url: %s", url)
	response, err := c.httpCli.Get(url)
	if err != nil {
		log.Errorln("Error requesting ", err)
		return nil, err
	}
	return response, nil
}

// Post Makes a post request to the given url. You are responsible for closing the response body.
func (c client) Post(url string, request []byte, r *http.Request) (*http.Response, error) {
	httpRequest, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(request))
	if err != nil {
		log.Errorln("Error creating request.", err)
		return nil, err
	}
	for _, header := range novekHeaders {
		if r.Header.Get(header) != "" {
			httpRequest.Header[header] = []string{r.Header.Get(header)}
		}
	}

	response, err := doRequest(httpRequest)
	defer response.Body.Close()
	if err != nil {
		log.Error(err)
		return nil, &app.ServerError{Message: "ERR_HTTP_PROXY_REQ"}
	}
	return response, nil
}
