package app

// App struct
type App struct {
	Config *Config
}

// WithConfig adds config to app
func (a *App) WithConfig() (err error) {
	config, err := NewConfig()
	if err != nil {
		return
	}
	a.Config = config
	return
}

// Init calls all set up functions of the app
func (a *App) Init() (err error) {
	err = a.WithConfig()
	if err != nil {
		return
	}
	return
}

// Close deinits app
func (a *App) Close() (err error) {
	return
}

// New create *App instance
func New() (app *App, err error) {
	if err != nil {
		return
	}
	app = &App{}
	return
}
