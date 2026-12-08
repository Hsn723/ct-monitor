package metrics

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hsn723/certspotter-client/api"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	namespace = "ct_monitor"
)

var (
	registry = prometheus.DefaultRegisterer

	metricsHandler = promhttp.InstrumentMetricHandler(registry, promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{
		ErrorHandling:     promhttp.ContinueOnError,
		EnableOpenMetrics: true,
		ErrorLog:          &metricsLogger{},
	}))

	factory = promauto.With(registry)

	certificates = factory.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "certificates",
			Help:      "Certificate information",
		},
		[]string{"domain", "dns_names", "issuer_name", "public_key_algorithm", "public_key_size", "public_key_curve"},
	)
)

type metricsLogger struct{}

func (l *metricsLogger) Println(v ...any) {
	slog.Error("metrics error", v...)
}

// MetricsProvider wraps the metrics.
type MetricsProvider struct {
	Certificates *prometheus.GaugeVec
}

// NewMetricsProvider creates a new MetricsProvider.
func NewMetricsProvider() *MetricsProvider {
	return &MetricsProvider{
		Certificates: certificates,
	}
}

func (m *MetricsProvider) RecordCertificate(domain string, issuance api.Issuance) {
	dnsNames := ""
	if len(issuance.Domains) > 0 {
		dnsNames = strings.Join(issuance.Domains, ",")
	}

	m.Certificates.WithLabelValues(
		domain,
		dnsNames,
		issuance.Issuer.Name,
		issuance.PubKey.Type,
		strconv.Itoa(issuance.PubKey.BitLength),
		issuance.PubKey.Curve,
	)
}

// NewMetricsServer creates a new HTTP server for metrics.
func NewMetricsServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           metricsHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
