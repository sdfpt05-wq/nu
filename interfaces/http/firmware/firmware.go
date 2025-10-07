package firmware

import (
	"bytes"
	"mime/multipart"
)

type UploadRequest struct {
	Writer   *multipart.Writer
	Data     *bytes.Buffer
	URL      string
	APIToken string
}
