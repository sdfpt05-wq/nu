package firmware

type IClient interface {
	Post(request UploadRequest) error
}
