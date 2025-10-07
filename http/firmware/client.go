package firmware

import (
	"bytes"
	"fmt"
	"net/http"

	"azure.com/novek/nu_device_manager/interfaces/http/firmware"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	log "github.com/sirupsen/logrus"
)

type client struct {
	httpCli     http.Client
	httpRequest cHttp.DoRequest
}

func NewClient(httpCli http.Client, httpRequest cHttp.DoRequest) firmware.IClient {
	return client{
		httpCli:     httpCli,
		httpRequest: httpRequest,
	}
}

func (c client) Post(request firmware.UploadRequest) (err error) {
	req, err := http.NewRequest(http.MethodPost, request.URL, request.Data)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", request.Writer.FormDataContentType())
	req.Header.Set("Authorization", "Token "+request.APIToken)
	client := &http.Client{}
	log.Info("Sending request...")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	body := &bytes.Buffer{}
	_, err = body.ReadFrom(resp.Body)
	if err != nil {
		return
	}
	resp.Body.Close()
	log.Infof("Status:%d", resp.StatusCode)
	log.Info(body)
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("expected status %d", http.StatusOK)
	}
	return
}
