package firmwaredownload

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

const (
	// DownloadUpdateIDHeader update id header
	DownloadUpdateIDHeader = "X-Novek-Update-ID"
	// DownloadUpdateSignature update id header
	DownloadUpdateSignature = "X-Novek-Update-Sig"
	// DownloadTotalReadHeader total read
	DownloadTotalReadHeader = "X-Novek-Total-Read"
	// DownloadChunkSizeHeader chunk size
	DownloadChunkSizeHeader = "X-Novek-Chunk-Size"
	// DownloadHashHeader file sha1 hash
	DownloadHashHeader = "X-Novek-Hash"
	// DownloadChunkHashHeader file sha1 hash
	DownloadChunkHashHeader = "X-Novek-Chunk-Hash"
	// DownloadFileSizeHeader file sha1 hash
	DownloadFileSizeHeader = "X-Novek-File-Size"
)

type Handler struct {
	validate *validator.Validate
}

func NewHandler(v *validator.Validate) Handler {
	return Handler{validate: v}
}

func (h Handler) GetIDFromRequest(r *http.Request) (uint, error) {
	id, err := request.GetIDFromRequest(r)
	if err != nil {
		// ctx.Logger.Error(err)
		err = &app.ValidationError{Message: "INVALID_ID"}
		return id, err
	}
	return id, nil
}

func (h Handler) GetRequestUpdateID(r *http.Request) (*uint, error) {
	var updateID *uint
	query := r.URL.Query()
	updateIDs := query.Get("update_id")
	var upID uint
	if updateIDs == "" {
		return updateID, nil
	} else {
		idInt, err := strconv.ParseInt(updateIDs, 10, 0)
		if err != nil {
			return updateID, &app.ValidationError{Message: "invalid update_id"}
		}
		upID = uint(idInt)
	}
	return &upID, nil
}

func (h Handler) GetChunkRequestData(r *http.Request) (chunkData firmwaredownload.ChunkData, err error) {
	chunkSizeH := r.Header.Get(DownloadChunkSizeHeader)
	if chunkSizeH == "" {
		msg := fmt.Sprintf("Missing %s header", DownloadChunkSizeHeader)
		err = &app.ValidationError{Message: msg}
		return
	}

	totalReadH := r.Header.Get(DownloadTotalReadHeader)
	if totalReadH == "" {
		msg := fmt.Sprintf("Missing %s header", DownloadTotalReadHeader)
		err = &app.ValidationError{Message: msg}
		return
	}

	chunkSize, err := strconv.ParseInt(chunkSizeH, 10, 0)
	if err != nil {
		err = &app.ValidationError{Message: "error parsing chunk hdr"}
		return
	}

	totalRead, err := strconv.ParseInt(totalReadH, 10, 0)
	if err != nil {
		err = &app.ValidationError{Message: "error parsing total hdr"}
		return
	}
	var hash, chunkHash string
	fileSize := new(uint)
	chunkData.ChunkSizeH = &chunkSize
	chunkData.TotalRead = &totalRead
	chunkData.ChunkHash = &chunkHash
	chunkData.Hash = &hash
	chunkData.FileSize = fileSize
	return
}

func (h Handler) GetDeviceUID(r *http.Request) string {
	vars := mux.Vars(r)
	deviceUID := vars["uid"]
	return strings.ToUpper(deviceUID)
}
