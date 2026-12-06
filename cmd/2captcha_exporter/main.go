package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	api2captcha "github.com/2captcha/2captcha-go"
	"github.com/Vinrobot/2captcha_exporter/internal"
	"github.com/Vinrobot/2captcha_exporter/internal/web"
	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"
)

const (
	exporterName = "2captcha_exporter"
	exporterSlug = "twocaptcha_exporter"
)

var (
	listenAddress = kingpin.Flag("listen-address", "Address to listen on").Envar("LISTEN_ADDRESS").Default(":9890").String()
	apiKey        = kingpin.Flag("api-key", "2captcha API key").Envar("TWOCAPTCHA_API_KEY").String()
	apiKeyFile    = kingpin.Flag("api-key-file", "Path to file containing the 2captcha API key").Envar("TWOCAPTCHA_API_KEY_FILE").ExistingFile()
)

func main() {
	kingpin.Version(version.Version)
	kingpin.Parse()

	if *apiKeyFile != "" {
		data, err := os.ReadFile(*apiKeyFile)
		if err != nil {
			log.Fatalf("Failed to read API key file: %v", err)
		}
		*apiKey = strings.TrimSpace(string(data))
	}

	if *apiKey == "" {
		log.Fatal("2captcha API key is required (--api-key-file, TWOCAPTCHA_API_KEY_FILE, --api-key or TWOCAPTCHA_API_KEY)")
	}

	log.Print(version.Print(exporterName))

	client := api2captcha.NewClient(*apiKey)

	registry := prometheus.NewRegistry()
	registry.MustRegister(
		versioncollector.NewCollector(exporterSlug),
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		internal.NewCollector(client),
	)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("/-/healthy", web.OkHandler)
	mux.HandleFunc("/-/ready", web.OkHandler)
	mux.HandleFunc("/{$}", web.IndexHandler)

	log.Printf("Listening on %s", *listenAddress)
	log.Fatal(http.ListenAndServe(*listenAddress, mux))
}
