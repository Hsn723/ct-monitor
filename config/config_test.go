//go:build test
// +build test

package config

import (
	"reflect"
	"testing"

	"github.com/Hsn723/ct-monitor/filter"
	"github.com/Hsn723/ct-monitor/mailer"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

func testLoad(t *testing.T, confFile string, expectedConfig *Config, isErrorExpected bool) {
	t.Helper()
	fs := afero.NewOsFs()
	actualConfig, err := Load(fs, confFile)
	if isErrorExpected {
		assert.Error(t, err)
	} else {
		assert.NoError(t, err)
	}
	if !reflect.DeepEqual(actualConfig, expectedConfig) {
		t.Errorf("expected %v, got %v", expectedConfig, actualConfig)
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title           string
		file            string
		expected        *Config
		isErrorExpected bool
	}{
		{
			title: "AllFields",
			file:  "t/full.toml",
			expected: &Config{
				Daemon:       true,
				ScanInterval: 1000,
				Domains: []DomainConfig{
					{
						Name:           "example.com",
						MatchWildcards: true,
					},
					{
						Name:              "example.jp",
						IncludeSubdomains: true,
						Filters: []filter.Config{
							{
								Path: "domain-filter",
								TLS:  true,
							},
						},
					},
				},
				Endpoint:       "dummy.endpoint",
				Token:          "dummy",
				PositionConfig: PositionConfig{Filename: "positions.toml"},
				AlertConfig:    AlertConfig{Mailer: SendgridMailer},
				SMTP: mailer.SMTPMailer{
					From:   "from@example.com",
					To:     "to@example.com",
					Server: "localhost",
					Port:   25,
				},
				Sendgrid: mailer.SendgridMailer{
					From:   "from@example.com",
					To:     "to@example.com",
					APIKey: "hoge",
				},
				FilterConfig: FilterConfig{
					Filters:     []string{"legacy-filter"},
					PostFilters: []string{"legacy-post-filter"},
				},
				Filters: []filter.Config{
					{
						Path:     "new-filter",
						CAFile:   "/path/to/filter/ca",
						CertFile: "/path/to/filter/cert",
						KeyFile:  "/path/to/filter/key",
						TLS:      true,
					},
					{
						Path:  "legacy-filter",
						Stage: filter.PreStage,
						TLS:   false,
					},
					{
						Path:  "legacy-post-filter",
						Stage: filter.PostStage,
						TLS:   false,
					},
				},
				MailTemplate: MailTemplate{
					Subject: "{{.Domain}}の証明書発行を検知しました",
					Body: `ct-monitorが{{.Domain}}の以下の証明書の発行を検知しました
{{range .Issuances}}
SHA256: {{.CertSHA256}}
{{end}}`,
				},
				CacheConfig: &CacheConfig{
					Username: "hoge",
					Password: "hige",
					DB:       1,
					Addresses: []string{
						"redis.example.com",
					},
					CAFile: "/path/to/ca.crt",
				},
			},
		},
		{
			title: "Defaults",
			file:  "t/defaults.toml",
			expected: &Config{
				ScanInterval: defaultScanInterval,
				Domains: []DomainConfig{
					{
						Name:           "example.com",
						MatchWildcards: true,
					},
					{
						Name:              "example.jp",
						IncludeSubdomains: true,
					},
				},
				Endpoint:       defaultCertspotterEndpoint,
				Token:          "",
				PositionConfig: PositionConfig{Filename: defaultPositionFile},
				AlertConfig:    AlertConfig{Mailer: NoOpMailer},
				SMTP: mailer.SMTPMailer{
					From:   "from@example.com",
					To:     "to@example.com",
					Server: "localhost",
					Port:   25,
				},
				Sendgrid: mailer.SendgridMailer{
					From:   "from@example.com",
					To:     "to@example.com",
					APIKey: "hoge",
				},
				MailTemplate: MailTemplate{
					Subject: DefaultSubjectTemplate,
					Body:    DefaultBodyTemplate,
				},
			},
		},
		{
			title:           "NoFile",
			file:            "t/dummy.toml",
			expected:        nil,
			isErrorExpected: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			testLoad(t, tc.file, tc.expected, tc.isErrorExpected)
		})
	}
}

func TestLoadEnv(t *testing.T) {
	t.Setenv(certspotterTokenEnv, "dummy-from-env")
	expected := &Config{
		ScanInterval: defaultScanInterval,
		Domains: []DomainConfig{
			{
				Name:           "example.com",
				MatchWildcards: true,
			},
			{
				Name:              "example.jp",
				IncludeSubdomains: true,
			},
		},
		Endpoint:       defaultCertspotterEndpoint,
		Token:          "dummy-from-env",
		PositionConfig: PositionConfig{Filename: defaultPositionFile},
		AlertConfig:    AlertConfig{Mailer: NoOpMailer},
		SMTP: mailer.SMTPMailer{
			From:   "from@example.com",
			To:     "to@example.com",
			Server: "localhost",
			Port:   25,
		},
		Sendgrid: mailer.SendgridMailer{
			From:   "from@example.com",
			To:     "to@example.com",
			APIKey: "hoge",
		},
		MailTemplate: MailTemplate{
			Subject: DefaultSubjectTemplate,
			Body:    DefaultBodyTemplate,
		},
	}
	testLoad(t, "t/defaults.toml", expected, false)
}

func testGetMailer(t *testing.T, conf Config, expected mailer.Mailer) {
	t.Helper()
	actual := conf.GetMailer(conf.AlertConfig.Mailer)
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetMailer(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title    string
		conf     Config
		expected mailer.Mailer
	}{
		{
			title: "SMTP",
			conf: Config{
				AlertConfig: AlertConfig{Mailer: SMTPMailer},
				SMTP:        mailer.SMTPMailer{},
			},
			expected: mailer.SMTPMailer{},
		},
		{
			title: "NoOp",
			conf: Config{
				AlertConfig: AlertConfig{Mailer: NoOpMailer},
				SMTP:        mailer.SMTPMailer{},
			},
			expected: mailer.NoOpMailer{},
		},
		{
			title: "Mispell",
			conf: Config{
				AlertConfig: AlertConfig{Mailer: "hoge"},
				SMTP:        mailer.SMTPMailer{},
			},
			expected: mailer.NoOpMailer{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			testGetMailer(t, tc.conf, tc.expected)
		})
	}
}
