package cron

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"azure.com/novek/nu_device_manager/api/devices"
	"azure.com/novek/nu_device_manager/api/firmwaredownload"
	"azure.com/novek/nu_device_manager/api/firmwarerelease"
	"azure.com/novek/nu_device_manager/api/organization"
	"azure.com/novek/nu_device_manager/api/proxy"
	"azure.com/novek/nu_device_manager/api/updates"
	db "azure.com/novek/nu_device_manager/database"
	"azure.com/novek/nu_device_manager/http/device"
	"azure.com/novek/nu_device_manager/models"
	"azure.com/novek/nu_device_manager/tracing"
	cHttp "dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/http"
	"github.com/go-co-op/gocron"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
)

const (
	SentViaHTTP       = "http"
	SentViaServiceBus = "service_bus"
)

type OutboxMessagePublisher struct{}

func NewOutboxMessagePublisher() *OutboxMessagePublisher {
	return &OutboxMessagePublisher{}
}

func (r *OutboxMessagePublisher) Start(ctx context.Context) {
	log.Info("Starting the Outbox Message Publisher")
	s := gocron.NewScheduler(time.UTC)

	_, err := s.Every(1).Hour().Do(r.PublishOutboxMessages)
	if err != nil {
		log.Error("Failed to create job: ", err)
		return
	}

	log.Info("Outbox Message Publisher cron job started")

	s.StartAsync()

	go func() {
		<-ctx.Done()
		log.Info("Context canceled, stopping the Outbox Message Publisher")
		s.Stop()
	}()
}

func (r *OutboxMessagePublisher) PublishOutboxMessages() {
	log.Info("Publishing outbox messages")
	err := godotenv.Load()
	if err != nil {
		log.Error("Error loading .env file: ", err)
		return
	}

	httpClient := &http.Client{
		Timeout: 120 * time.Second,
	}
	httpRequest := cHttp.Request{}
	client := device.NewClient(*httpClient, &httpRequest)

	dbClient := db.NewDBConnection()
	devRepo := devices.NewRepository(dbClient)
	orgRepo := organization.NewRepository(dbClient)
	orgService := organization.NewService(orgRepo)
	deviceService := devices.NewService(devRepo, orgRepo)
	fwrRepo := firmwarerelease.NewRepository(dbClient)
	updatesRepo := updates.NewRepository(dbClient)
	proxyRepo := proxy.NewRepository(dbClient)
	fwdRepo := firmwaredownload.NewRepository(dbClient)

	updateService := updates.NewService(updatesRepo, devRepo, orgRepo, fwrRepo, fwdRepo)
	fwdService := firmwaredownload.NewService(fwdRepo, devRepo, fwrRepo, updateService)
	tracer := tracing.GetTracerInstance()
	proxyService := proxy.NewService(proxyRepo, client, devRepo, false, deviceService, orgRepo, orgService, fwrRepo, updatesRepo, fwdService, tracer)

	outboxMessages, err := devRepo.FindUnpublishedOutboxMessages()
	if err != nil {
		log.Error("Failed to retrieve outbox messages: ", err)
		return
	}

	for _, msg := range outboxMessages {
		deviceMessage := &models.DeviceMessage{
			DeviceID:     msg.DeviceID,
			DeviceMCU:    msg.DeviceMCU,
			UUID:         msg.UUID,
			Message:      msg.Message,
			Published:    msg.Published,
			Error:        msg.Error,
			ErrorMessage: msg.ErrorMessage,
			PublishedAt:  msg.PublishedAt,
		}

		success := false
		for i := 0; i < 3; i++ {
			err := proxyService.SendToServiceBusQueue(deviceMessage)
			if err == nil {
				msg.SentVia = SentViaServiceBus
				success = true
				continue
			} else {
				baseURL, err := proxyService.GetProxyBaseURL(&msg.Device.OrganizationID)
				if err != nil {
					log.Error("Error getting proxy base URL: ", err)
					continue
				}
				url := fmt.Sprintf("%s/-/%s/messages?uuid=%s", baseURL, msg.DeviceMCU, msg.UUID)
				request, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte(msg.Message)))
				if err != nil {
					log.Error("Error creating HTTP request: ", err)
					time.Sleep(2 * time.Second)
					continue
				}
				request.Header.Set("Content-Type", "application/json")
				res, err := http.DefaultClient.Do(request)
				if err != nil {
					defer res.Body.Close()
					log.Error("HTTP request error: ", err)
					time.Sleep(2 * time.Second)
					continue
				}
				if res.StatusCode == http.StatusOK {
					res.Body.Close()
					msg.SentVia = SentViaHTTP
				}
				res.Body.Close()
			}
		}
		if success {
			msg.Published = true
			now := time.Now().UTC()
			msg.PublishedAt = &now
		} else {
			msg.Error = true
			msg.ErrorMessage = "Failed to republish."
		}

		err = devRepo.UpdateOutboxMessage(&msg)
		if err != nil {
			log.Error("Failed to update outbox message: ", err)
		}
	}

	// Delete successfully published messages
	err = devRepo.DeletePublishedOutboxMessages()
	if err != nil {
		log.Error("Failed to delete published outbox messages: ", err)
	}
}
