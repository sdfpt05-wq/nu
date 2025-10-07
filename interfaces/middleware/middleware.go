package middleware

type Middleware interface {
	// Handle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel, authCtl *auth.Controller) http.HandlerFunc
	//	ProxyHandle(f func(*app.Context, http.ResponseWriter, *http.Request) error, authLevel models.AuthLevel, authCtl *auth.Controller) http.HandlerFunc
}
