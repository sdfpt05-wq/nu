package cmd

import (
	"crypto/tls"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"azure.com/novek/nu_device_manager/app"
	"azure.com/novek/nu_device_manager/database"
	api "azure.com/novek/nu_device_manager/router"
	"azure.com/novek/nu_device_manager/tracing"
	"dev.azure.com/novekio/novek-cloud/_git/common-go.git/pkg/config"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/acme/autocert"
)

func getSelfSignedOrLetsEncryptCert(certManager *autocert.Manager, domain string, debug bool) func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	return func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
		dirCache, ok := certManager.Cache.(autocert.DirCache)
		if !ok {
			dirCache = "certs"
		}

		// force server name, some clients do not support SNI on mbed tls
		hello.ServerName = domain

		keyFile := filepath.Join(string(dirCache), hello.ServerName+".key")
		crtFile := filepath.Join(string(dirCache), hello.ServerName+".crt")
		certificate, err := tls.LoadX509KeyPair(crtFile, keyFile)
		if err != nil {
			if debug {
				log.Errorf("%s\nFalling back to Letsencrypt\n", err)
			}

			return certManager.GetCertificate(hello)
		}
		if debug {
			log.Info("Loaded selfsigned certificate.")
		}
		return &certificate, err
	}
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}

func monitorMemory() {
	for {
		time.Sleep(10 * time.Second)
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		log.Infof("Alloc = %v MiB", bToMb(m.Alloc))
		log.Infof("NumGC = %v", m.NumGC)
		log.Infof("NumGoroutine =% d", runtime.NumGoroutine())
	}
}

type LoggingListener struct {
	net.Listener
	tracing.TracerInterface
}

func (l *LoggingListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err == nil {
		log.Printf("New connection from %s", conn.RemoteAddr())
	}

	// publish event when a new connection is made
	l.TracerInterface.RecordEvent("new_connection", map[string]interface{}{
		"remote_addr": conn.RemoteAddr(),
	})
	return conn, err
}

func getNetListener(addr string) (netListener net.Listener) {
	netListener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	tracer := tracing.GetTracerInstance()
	netListener = &LoggingListener{netListener, tracer}
	return
}

var serveProxyCommand = &cobra.Command{
	Use:   "proxy_serve",
	Short: "serve the proxy api",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		go monitorMemory()

		log.Info("Creating Api")
		err = godotenv.Load()
		if err != nil {
			log.Error(err)
			return
		}
		cwl, err := config.Get("CORS_WHITE_LIST")
		if err != nil {
			log.Error(err)
			return
		}
		cors := handlers.CORS(
			handlers.AllowedOrigins([]string{cwl}),
			handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "OPTIONS"}),
			handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		)
		app, err := app.New()
		if err != nil {
			log.Error("Unable to create App")
			return
		}
		err = app.Init()
		if err != nil {
			return
		}
		defer app.Close()

		log.Info("Creating Api")
		api, err := api.New(app)
		if err != nil {
			log.Error("Unable to create Api")
			return
		}
		dbClient := database.NewDBConnection()
		router := mux.NewRouter()
		router.PathPrefix("/debug/pprof/").Handler(http.DefaultServeMux)
		err = api.InitProxyRouter(router, dbClient)
		if err != nil {
			log.Error("Error Occured While Intiating Proxy Api Routes")
			return err
		}
		// err = rt.InitProxyRouter(router, dbClient)
		if err != nil {
			log.Error("Error Occured While Intiating Proxy Api Routes")
			return err
		}

		idleTimeout := config.GetAsIntOrDefault("PROXY_IDLE_TIMEOUT", 120)
		log.Infof("Idle Timeout: %d minutes", idleTimeout)

		noSsl, _ := cmd.Flags().GetBool("no-ssl")
		if noSsl {

			netListener := getNetListener(":8010")

			server := http.Server{
				Handler:     cors(router),
				Addr:        ":8010",
				ReadTimeout: time.Minute * time.Duration(idleTimeout),
			}
			log.Infof("Server listening on %s", server.Addr)
			err = server.Serve(netListener)
			if err != nil {
				log.Error(err)
			}
			return
		}

		domain, err := config.Get("PROXY_DOMAIN")
		if err != nil {
			log.Error(err)
			return
		}
		log.Info("TLS domain: ", domain)

		cwd, err := os.Getwd()
		if err != nil {
			log.Error(err)
			return
		}

		certsPath := cwd + "/certs"
		log.Info("Certs Path: ", certsPath)

		_, err = os.Stat(certsPath)
		if os.IsNotExist(err) {
			log.Error(err)
			return
		}

		certManager := autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(domain),
			Cache:      autocert.DirCache(certsPath),
		}

		tlsConfig := certManager.TLSConfig()
		tlsConfig.GetCertificate = getSelfSignedOrLetsEncryptCert(&certManager, domain, false)
		proxyAddr, err := config.Get("PROXY_ADDRESS")
		if err != nil {
			log.Error(err)
			return
		}
		netListener := getNetListener(proxyAddr)

		server := http.Server{
			Handler:     cors(router),
			ReadTimeout: time.Minute * time.Duration(idleTimeout),
			TLSConfig:   tlsConfig,
		}

		log.Infof("Server listening on %s", proxyAddr)

		if err := server.ServeTLS(netListener, "", ""); err != nil {
			log.Error(err)
		}
		return
	},
}

func init() {
	rootCmd.AddCommand(serveProxyCommand)
	serveProxyCommand.Flags().Bool("no-ssl", false, "run the server without ssl")
}
