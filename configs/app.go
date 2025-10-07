package configs

import (
	"azure.com/novek/nu_device_manager/tracing"
)

// App struct
type Config struct {
	Configs *Configs
	Tracer  tracing.TracerInterface
}

// WithConfig adds config to app
func (c *Config) WithConfig() (err error) {
	config, err := NewConfig()
	if err != nil {
		return
	}
	c.Configs = config
	return
}

func (c *Config) WithTracer() (err error) {
	appName := &c.Configs.NRAppName
	appLicense := &c.Configs.NRAppLicense
	if *appName == "" || *appLicense == "" {
		appName = nil
		appLicense = nil
	}
	c.Tracer = tracing.NewTracer(appName, appLicense)
	return
}

// Init calls all set up functions of the app
func (c *Config) Init() (err error) {
	err = c.WithConfig()
	if err != nil {
		return
	}
	err = c.WithTracer()
	if err != nil {
		return
	}
	return
}

// Close deinits app
func (c *Config) Close() (err error) {
	return
}

// New create *App instance
func New() (config *Config, err error) {
	if err != nil {
		return
	}
	config = &Config{}
	return
}
