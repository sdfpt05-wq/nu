package app

// Config holds configuration info
type Config struct{}

// NewConfig creates a *Config instance
func NewConfig() (config *Config, err error) {
	config = &Config{}
	return
}
