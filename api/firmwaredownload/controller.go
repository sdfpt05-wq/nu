package firmwaredownload

/*
#include <stdio.h>
#include <stdint.h>

#define IMAGE_MAGIC 0xCAF
#define IMAGE_SIG_BUFF_SIZE 128

typedef struct {
    uint16_t image_magic;
    uint32_t data_size;
    uint8_t image_type;
    uint8_t version_major;
    uint8_t version_minor;
    uint8_t version_patch;
    uint8_t sig_len;
    uint8_t sig[IMAGE_SIG_BUFF_SIZE];
} image_hdr_t;

int load_struct(image_hdr_t* header, const char* path) {

	FILE* f = fopen(path, "rb");

    if(!f){
        printf("[ERR] unable to open file %s", path);
        return -2;
    }

	size_t r = fread((void*)header, sizeof(image_hdr_t), 1, f);
	fclose(f);

    if(!r){
        printf("[ERR] fread returned %d", (int)r);
        return -1;
    }

	return 0;
}
*/
import "C"

import (
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/common/api/response"
	"azure.com/novek/nu_device_manager/interfaces/api/firmwaredownload"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/api/request"
)

type Controller struct {
	handler Handler
	service firmwaredownload.IService
}

func NewController(handler Handler, fwdService firmwaredownload.IService) Controller {
	return Controller{
		handler: handler,
		service: fwdService,
	}
}

// Check checks for available updates
func (c *Controller) Check(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	deviceUID := c.handler.GetDeviceUID(r)
	update, err := c.service.Check(deviceUID)
	if err != nil {
		return
	}
	if update == nil {
		err = &app.NotFoundError{Message: "NO_UPDATE"}
		return
	}

	ids := strconv.Itoa(int(update.ID))

	imgHeader := C.image_hdr_t{}

	if C.load_struct(&imgHeader, C.CString(update.ImagePath)) != 0 {
		err = &app.ServerError{Message: "GET_FIRMWARE_SIGNATURE_ERR"}
		return
	}

	sig := make([]byte, int(imgHeader.sig_len))
	// kill me
	for i := 0; i < int(imgHeader.sig_len); i++ {
		sig[i] = byte(imgHeader.sig[i])
	}

	w.Header().Set(DownloadUpdateIDHeader, ids)
	w.Header().Set(DownloadUpdateSignature, hex.EncodeToString(sig))

	_, err = w.Write([]byte{})
	if err != nil {
		return err
	}
	return
}

// Get down
func (c *Controller) Get(ctx *app.Context, w http.ResponseWriter, r *http.Request) error {
	updateID, err := c.handler.GetIDFromRequest(r)
	if err != nil {
		return err
	}
	var hash string
	data, err := c.service.GetBytes(updateID, &hash)
	if err != nil {
		return err
	}
	w.Header().Set(DownloadHashHeader, hash)
	w.Header().Set(DownloadFileSizeHeader, fmt.Sprintf("%d", len(data)))
	_, err = w.Write(data)
	if err != nil {
		return err
	}
	return nil
}

// GetChunk down
func (c *Controller) GetChunk(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateID, err := c.handler.GetIDFromRequest(r)
	if err != nil {
		return err
	}
	chunkData, err := c.handler.GetChunkRequestData(r)
	if err != nil {
		return err
	}
	data, err := c.service.GetChunkBytes(updateID, &chunkData)
	if err != nil {
		return err
	}
	w.Header().Set(DownloadHashHeader, *chunkData.Hash)
	w.Header().Set(DownloadChunkHashHeader, *chunkData.ChunkHash)
	w.Header().Set(DownloadTotalReadHeader, fmt.Sprintf("%d", *chunkData.TotalRead))
	w.Header().Set(DownloadChunkSizeHeader, fmt.Sprintf("%d", *chunkData.ChunkSizeH))
	w.Header().Set(DownloadFileSizeHeader, fmt.Sprintf("%d", *chunkData.FileSize))

	_, err = w.Write(data)
	if err != nil {
		return err
	}
	return
}

// Events get download events
func (c *Controller) Events(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	updateID, err := c.handler.GetRequestUpdateID(r)
	if err != nil {
		return
	}

	events, err := c.service.GetEvents(updateID)
	if err != nil {
		return
	}
	response.HandleResponse(ctx, w, response.RequestData{
		Data: events,
	})
	return
}

// ACKUpdate acknowledges update
func (c *Controller) ACKUpdate(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := request.GetIDFromRequest(r)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ValidationError{Message: "INVALID_ID"}
		return
	}
	err = c.service.ACKUpdate(id)
	if err != nil {
		return
	}

	response.HandleResponse(ctx, w, response.RequestData{
		Data: nil,
	})
	return
}

// CompleteDownload mark download complete
func (c *Controller) CompleteDownload(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := request.GetIDFromRequest(r)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ValidationError{Message: "INVALID_ID"}
		return
	}

	err = c.service.CompleteDownload(id)
	if err != nil {
		return
	}

	_, err = w.Write([]byte{})
	if err != nil {
		return err
	}
	return
}

// CompleteFlash mark firmwarerelease flashing as complete
func (c *Controller) CompleteFlash(ctx *app.Context, w http.ResponseWriter, r *http.Request) (err error) {
	id, err := request.GetIDFromRequest(r)
	if err != nil {
		ctx.Logger.Error(err)
		err = &app.ValidationError{Message: "INVALID_ID"}
		return
	}
	err = c.service.CompleteFlash(id)
	if err != nil {
		return
	}

	_, err = w.Write([]byte{})
	if err != nil {
		return err
	}
	return
}
