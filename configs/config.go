package configs

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

// ProxyConfig config
type ProxyConfig struct {
	ProxyThrottleCount int
	ProxyStaticBaseURL string
	ProxyDomain        string
	ProxyAddress       string
	ProxyIdleTimeout   int
}

// Configs holds configuration info
type Configs struct {
	APIHost               string
	APIPort               int
	APIVersion            string
	CorsWhitelist         string
	DatabaseURI           string
	ImagesVolume          string
	DevicesVolume         string
	NRAppName             string
	NRAppLicense          string
	TransactionsEngineURL string
	ProxyConfig
}

// GetVarFromEnv gets string variable from env
func (config *Configs) GetVarFromEnv(envName string) (env string, err error) {
	env, exists := os.LookupEnv(envName)
	if !exists {
		err = fmt.Errorf("Env variable %s is not set", envName)
	}
	return
}

func (config *Configs) loadEnvVariables() (err error) {
	err = godotenv.Load()
	if err != nil {
		log.Error(err)
		return
	}

	config.APIVersion, err = config.GetVarFromEnv("API_VERSION")
	if err != nil {
		return
	}

	config.CorsWhitelist, err = config.GetVarFromEnv("CORS_WHITE_LIST")
	if err != nil {
		return
	}

	config.APIHost, err = config.GetVarFromEnv("API_HOST")
	if err != nil {
		return
	}

	port, err := config.GetVarFromEnv("API_PORT")
	if err != nil {
		return
	}

	config.APIPort, err = strconv.Atoi(port)
	if err != nil {
		log.Error(err)
		return
	}

	config.DatabaseURI, err = config.GetVarFromEnv("DATABASE_URI")
	if err != nil {
		return
	}

	config.ImagesVolume, err = config.GetVarFromEnv("IMAGES_VOLUME")
	if err != nil {
		return
	}

	// check if path exists
	_, err = os.Stat(config.ImagesVolume)
	if os.IsNotExist(err) {
		log.Error(err)
		return
	}

	err = unix.Access(config.ImagesVolume, unix.W_OK)
	if err != nil {
		log.Error(err)
		return
	}

	config.DevicesVolume, err = config.GetVarFromEnv("DEVICES_VOLUME")
	if err != nil {
		return
	}

	// check if path exists
	_, err = os.Stat(config.DevicesVolume)
	if os.IsNotExist(err) {
		log.Error(err)
		return
	}

	err = unix.Access(config.DevicesVolume, unix.W_OK)
	if err != nil {
		log.Error(err)
		return
	}

	config.ProxyDomain, err = config.GetVarFromEnv("PROXY_DOMAIN")
	if err != nil {
		return
	}

	config.ProxyAddress, err = config.GetVarFromEnv("PROXY_ADDRESS")
	if err != nil {
		return
	}

	config.ProxyStaticBaseURL, err = config.GetVarFromEnv("DEVICE_PROXY_BASE_URL")
	if err != nil {
		return
	}

	proxyIdle, err := config.GetVarFromEnv("PROXY_IDLE_TIMEOUT")
	if err != nil {
		return
	}

	config.ProxyIdleTimeout, err = strconv.Atoi(proxyIdle)
	if err != nil {
		return
	}

	proxyThrottleCountstr, err := config.GetVarFromEnv("DEVICE_PROXY_THROTTLE")
	if err != nil {
		return
	}

	config.ProxyThrottleCount, err = strconv.Atoi(proxyThrottleCountstr)
	if err != nil {
		log.Error(err)
	}

	config.TransactionsEngineURL, err = config.GetVarFromEnv("TRANSACTIONS_ENGINE_URL")
	if err != nil {
		return
	}

	config.NRAppName, _ = config.GetVarFromEnv("NEW_RELIC_APP_NAME")
	config.NRAppLicense, _ = config.GetVarFromEnv("NEW_RELIC_APP_LICENSE")

	return
}

// NewConfig creates a *Configs instance
func NewConfig() (config *Configs, err error) {
	config = &Configs{}
	err = config.loadEnvVariables()
	return
}
