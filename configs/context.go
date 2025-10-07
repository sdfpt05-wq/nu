package configs

import (
	"context"

	"azure.com/novek/nu_device_manager/models"
	"github.com/sirupsen/logrus"
)

// Context custom context
type Context struct {
	context.Context
	Logger logrus.FieldLogger
	Config *Config
	APIKey *models.APIKey
	Device *models.Device
}

// WithLogger context with logger
func (c *Context) WithLogger(logger logrus.FieldLogger) *Context {
	ct := *c
	ct.Logger = logger
	return &ct
}

// WithConfig context with *Config
func (c *Context) WithConfig(config *Config) *Context {
	ct := *c
	ct.Config = config
	return &ct
}

// WithAPIKey context with *APIKey
func (c *Context) WithAPIKey(apiKey *models.APIKey) *Context {
	ct := *c
	ct.APIKey = apiKey
	return &ct
}

// WithDevice context with *models.Device
func (c *Context) WithDevice(dev *models.Device) *Context {
	ct := *c
	ct.Device = dev
	return &ct
}

// NewContext returns custom context
func NewContext(c context.Context) (ctx *Context, err error) {
	ctx = &Context{
		Context: c,
	}
	return
}
