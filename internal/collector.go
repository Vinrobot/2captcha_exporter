package internal

import (
	"log"
	"time"

	api2captcha "github.com/2captcha/2captcha-go"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	upDesc = prometheus.NewDesc(
		"twocaptcha_up",
		"Whether the last query to the 2captcha API succeeded",
		nil, nil,
	)
	balanceDesc = prometheus.NewDesc(
		"twocaptcha_balance_usd",
		"Current 2captcha account balance in USD",
		nil, nil,
	)
	scrapeDurationDesc = prometheus.NewDesc(
		"twocaptcha_scrape_duration_seconds",
		"Duration of the last 2captcha API query in seconds",
		nil, nil,
	)
)

type collector struct {
	client *api2captcha.Client
}

var _ prometheus.Collector = (*collector)(nil)

func NewCollector(client *api2captcha.Client) *collector {
	return &collector{client: client}
}

func (c *collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- upDesc
	ch <- balanceDesc
	ch <- scrapeDurationDesc
}

func (c *collector) Collect(ch chan<- prometheus.Metric) {
	started := time.Now()
	balance, err := c.client.GetBalance()
	elapsed := time.Since(started).Seconds()

	if err != nil {
		log.Printf("Failed to query 2captcha: %v", err)
		ch <- prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 0)
	} else {
		ch <- prometheus.MustNewConstMetric(upDesc, prometheus.GaugeValue, 1)
		ch <- prometheus.MustNewConstMetric(balanceDesc, prometheus.GaugeValue, balance)
	}

	ch <- prometheus.MustNewConstMetric(scrapeDurationDesc, prometheus.GaugeValue, elapsed)
}
