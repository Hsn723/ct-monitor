package config

import (
	"reflect"
	"strings"

	"github.com/Hsn723/ct-monitor/filter"
	"github.com/Hsn723/ct-monitor/mailer"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

const (
	DefaultConfigFile          = "/etc/ct-monitor/config.toml"
	defaultPositionFile        = "/var/log/ct-monitor/positions.toml"
	defaultMailer              = NoOpMailer
	defaultCertspotterEndpoint = "https://api.certspotter.com/v1/issuances"
	certspotterTokenEnv        = "CERTSPOTTER_TOKEN"
	DefaultSubjectTemplate     = "Certificate Transparency Notification for {{.Domain}}"
	DefaultBodyTemplate        = `ct-monitor has observed the issuance of the following certificate{{ if gt (len .Issuances) 1}}s{{end}} for the {{.Domain}} domain:
{{range .Issuances}}
Issuer Friendly Name: {{.Issuer.FriendlyName}}
Issuer Distinguished Name: {{.Issuer.Name}}
DNS Names: {{.Domains}}
Validity: {{.NotBefore}} - {{.NotAfter}}
SHA256: {{.CertSHA256}}
TBS SHA256: {{.TBSSHA256}}

{{.ProblemReporting}}
{{end}}`

	defaultScanInterval = 3600
)

// Config contains the configuration for ct-monitor.
type Config struct {
	// CacheConfig represents the configuration for caching issuance data.
	CacheConfig *CacheConfig `mapstructure:"cache_config"`
	// AmazonSES represents the mailer configuration for using Amazon Simple Email Service.
	AmazonSES mailer.AmazonSESMailer `mapstructure:"amazonses"`
	// Sendgrid represents the mailer configuration for using Sendgrid.
	Sendgrid mailer.SendgridMailer `mapstructure:"sendgrid"`
	// MailTemplate represents template strings for emails being sent out.
	MailTemplate MailTemplate `mapstructure:"mail_template"`
	// Endpoint is the CertSpotter API endpoint.
	// This defaults to "https://api.certspotter.com/v1/issuances".
	Endpoint string `mapstructure:"certspotter_endpoint"`
	// Token is the token used for interacting with the CertSpotter API.
	// This can also be provided via the CERTSPOTTER_TOKEN environment variable.
	Token string `mapstructure:"certspotter_token"`
	// ServerCert is the path to the server certificate file for the API server.
	ServerCert string `mapstructure:"server_cert"`
	// ServerKey is the path to the server certificate key.
	ServerKey string `mapstructure:"api_key"`
	// MetricsCert is the path to the metrics server certificate file for the metrics server.
	MetricsCert string `mapstructure:"metrics_cert"`
	// MetricsKey is the path to the metrics server certificate key.
	MetricsKey string `mapstructure:"metrics_key"`
	// AlertConfig represents the configuration for alert mails.
	AlertConfig AlertConfig `mapstructure:"alert_config"`
	// PositionConfig represents the configuration for recording log position.
	PositionConfig PositionConfig `mapstructure:"position_config"`
	// Domains is a list of domain configurations.
	Domains []DomainConfig `mapstructure:"domain"`
	// FilterConfig represent filter plugin configuration.
	FilterConfig FilterConfig `mapstructure:"filter_config,omitempty"`
	// Filters is a list of global filters.
	Filters []filter.Config `mapstructure:"filter,omitempty"`
	// SMTP represents the mailer configuration for using plain SMTP.
	SMTP mailer.SMTPMailer `mapstructure:"smtp"`
	// ScanInterval is the interval in seconds between scans when running in daemon mode.
	ScanInterval int `mapstructure:"scan_interval"`
	// ListenPort is the port on which to listen for HTTP requests.
	ListenPort uint `mapstructure:"listen_port"`
	// MetricsPort is the port on which to expose metrics.
	MetricsPort uint `mapstructure:"metrics_port"`
	// Daemon enables daemon mode.
	Daemon bool `mapstructure:"daemon"`
}

// DomainConfig contains domain configurations.
type DomainConfig struct {
	// Name is the FQDN of the domain to query for.
	Name string `mapstructure:"name"`
	// Mailer is the name of the mail provider to use for this domain.
	// If not provided, the global configuration in alert_config is used.
	Mailer Mailer `mapstructure:"mailer_config"`
	// Filters is a list of filters to apply specific to this domain. These run after the global filters.
	Filters []filter.Config `mapstructure:"filter"`
	// MatchWildcards should be set to true to include wildcards.
	MatchWildcards bool `mapstructure:"match_wildcards"`
	// IncludeSubdomains should be set to true if subdomains should also be scanned.
	IncludeSubdomains bool `mapstructure:"include_subdomains"`
}

// AlertConfig contains alert configuration.
type AlertConfig struct {
	// Mailer is the name of the mail provider to use.
	// If the provider doesn't exist or isn't configured,
	// the no-op mailer will be used.
	Mailer Mailer `mapstructure:"mailer_config"`
}

// PositionConfig represents a position file config.
type PositionConfig struct {
	Filename string `mapstructure:"filename"`
}

// FilterConfig represents filter plugin configuration. It is now deprecated.
type FilterConfig struct {
	// Filters are global filters that run before any other filters.
	Filters []string `mapstructure:"filters"`
	// PostFilters are global filters that run after all other filters.
	PostFilters []string `mapstructure:"post_filters"`
}

// CacheConfig represents cache configuration.
type CacheConfig struct {
	// Username is the username for the key store.
	Username string `mapstructure:"username"`
	// Password is the password for the key store.
	Password string `mapstructure:"password"`
	// CAFile is the path to the CA certificate file for the key store's server certificate.
	CAFile string `mapstructure:"ca_file"`
	// Addresses is a list of addresses for the key store.
	Addresses []string `mapstructure:"addresses"`
	// DB is the database number for the key store.
	DB int `mapstructure:"db"`
	// TLS indicates whether to use TLS for the key store connection.
	TLS bool `mapstructure:"tls"`
}

// MailTemplate represents template strings for emails being sent out.
// The following variables are made available for templating.
//
//	Domain: the configured domain name which was queried.
//	Issuances: the Issuance object returned by the certspotter API.
type MailTemplate struct {
	Subject string `mapstructure:"subject"`
	Body    string `mapstructure:"body"`
}

// Mailer represents a mailer name.
type Mailer string

const (
	AmazonSESMailer Mailer = "amazonses"
	SendgridMailer  Mailer = "sendgrid"
	SMTPMailer      Mailer = "smtp"
	NoOpMailer      Mailer = "none"
)

// Load loads the configuration from file.
func Load(fs afero.Fs, confFile string) (conf *Config, err error) {
	v := viper.New()
	v.SetConfigFile(confFile)
	v.SetFs(fs)
	v.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	conf = &Config{
		ScanInterval: defaultScanInterval,
		Endpoint:     defaultCertspotterEndpoint,
		AlertConfig: AlertConfig{
			Mailer: defaultMailer,
		},
		PositionConfig: PositionConfig{
			Filename: defaultPositionFile,
		},
		MailTemplate: MailTemplate{
			Subject: DefaultSubjectTemplate,
			Body:    DefaultBodyTemplate,
		},
	}
	if err := v.Unmarshal(&conf); err != nil {
		return nil, err
	}
	if conf.Token == "" {
		conf.Token = v.GetString(certspotterTokenEnv)
	}
	conf.convertLegacyFilters()
	return conf, nil
}

func (c *Config) convertLegacyFilters() {
	if len(c.FilterConfig.Filters) == 0 && len(c.FilterConfig.PostFilters) == 0 {
		return
	}
	if c.Filters == nil {
		c.Filters = []filter.Config{}
	}
	for _, f := range c.FilterConfig.Filters {
		c.Filters = append(c.Filters, filter.Config{
			Path:  f,
			Stage: filter.PreStage,
		})
	}
	for _, f := range c.FilterConfig.PostFilters {
		c.Filters = append(c.Filters, filter.Config{
			Path:  f,
			Stage: filter.PostStage,
		})
	}
}

// GetMailer retrieves a Mailer instance from the configuration.
func (c *Config) GetMailer(name Mailer) (m mailer.Mailer) {
	defer func() {
		if err := recover(); err != nil {
			m = mailer.NoOpMailer{}
			return
		}
	}()
	r := reflect.ValueOf(c)
	f := reflect.Indirect(r).FieldByNameFunc(func(s string) bool {
		return strings.ToLower(s) == string(name)
	})
	m = f.Interface().(mailer.Mailer)
	return m
}
