package firmwareupload

type IService interface {
	Upload(opt FirmwareUploadOpt) (err error)
}
