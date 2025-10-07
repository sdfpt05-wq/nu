package firmwareupload

import (
	"bytes"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwareupload"
	"azure.com/novek/nu_device_manager/interfaces/http/firmware"
)

type service struct {
	client firmware.IClient
	Ctx    *app.Context
}

func NewService(client firmware.IClient, ctx *app.Context) firmwareupload.IService {
	return &service{
		client: client,
		Ctx:    ctx,
	}
}

func (s service) Upload(opt firmwareupload.FirmwareUploadOpt) (err error) {
	file, err := os.Open(opt.FilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("firmwarerelease", filepath.Base(opt.FilePath))
	if err != nil {
		return err
	}
	_, err = io.Copy(part, file)
	extraParams := map[string]string{
		"release_type": string(opt.ReleaseType),
		"version":      opt.Version,
	}
	for key, val := range extraParams {
		_ = writer.WriteField(key, val)
	}
	err = writer.Close()
	if err != nil {
		return err
	}
	req := firmware.UploadRequest{
		Writer:   writer,
		Data:     body,
		URL:      opt.URL,
		APIToken: opt.APIToken,
	}
	return s.client.Post(req)
}
