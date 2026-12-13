//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE
package monitor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/cacher"
	"github.com/Hsn723/ct-monitor/config"
	"github.com/Hsn723/ct-monitor/filter"
	"github.com/Hsn723/ct-monitor/mailer"
	"github.com/Hsn723/ct-monitor/metrics"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

var (
	ErrCheckIssuances = errors.New("some issuances could not be retrieved")
)

type IMonitor interface {
	Run(ctx context.Context) error
}

type Monitor struct {
	fs       afero.Fs
	position *viper.Viper
	cache    cacher.ICacher
	config   *config.Config
	metrics  *metrics.MetricsProvider
	once     sync.Once
}

type mailTemplateVars struct {
	Domain    string
	Issuances []api.Issuance
}

func NewMonitor(cfg *config.Config, fs afero.Fs) *Monitor {
	pos := viper.New()
	pos.SetFs(fs)
	return &Monitor{
		config:   cfg,
		fs:       fs,
		position: pos,
		metrics:  metrics.NewMetricsProvider(),
	}
}

func getDomainConfigName(domain string) string {
	return strings.ReplaceAll(domain, ".", "-")
}

func getTemplatedMailContent(templateString string, vars mailTemplateVars) (string, error) {
	tmpl, err := template.New("template").Parse(templateString)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, vars)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func sendMail(mailSender mailer.Mailer, tplVars mailTemplateVars, mt config.MailTemplate) error {
	subject, err := getTemplatedMailContent(mt.Subject, tplVars)
	if err != nil {
		return err
	}
	body, err := getTemplatedMailContent(mt.Body, tplVars)
	if err != nil {
		return err
	}
	slog.Info("sending report", "domain", tplVars.Domain)
	return mailSender.Send(subject, body)
}

func (m *Monitor) createFile(path string) error {
	if _, err := m.fs.Stat(path); os.IsNotExist(err) {
		if err := m.fs.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		file, err := m.fs.Create(path)
		if err != nil {
			return err
		}
		file.Close()
	}
	return nil
}

func (m *Monitor) initPosition() error {
	filename := m.config.PositionConfig.Filename
	m.position.SetConfigFile(filename)
	if err := m.createFile(filename); err != nil {
		return fmt.Errorf("failed to create position file: %w", err)
	}
	if err := m.position.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("failed to read position file: %w", err)
		}
	}
	slog.Info("using position file", "path", m.position.ConfigFileUsed())
	m.position.WatchConfig()
	return nil
}

func (m *Monitor) initCache() error {
	if m.config.CacheConfig == nil {
		slog.Info("cache configuration not provided, skipping cache initialization")
		m.cache = &cacher.NoOpCacher{}
		return nil
	}
	cacher, err := cacher.NewKVSCacher(m.fs, *m.config.CacheConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}
	m.cache = cacher
	return nil
}

func (m *Monitor) init() error {
	var initErr error
	m.once.Do(func() {
		if err := m.initPosition(); err != nil {
			initErr = err
			return
		}
		if err := m.initCache(); err != nil {
			initErr = err
			return
		}
	})
	return initErr
}

func (m *Monitor) cacheIssuances(ctx context.Context, domain string, issuances []api.Issuance) {
	if err := m.cache.SaveIssuances(ctx, domain, issuances); err != nil {
		slog.Error("failed to cache issuances", "error", err.Error(), "domain", domain)
	}
}

func (m *Monitor) cachePosition(ctx context.Context, domain string, position uint64) {
	if err := m.cache.SavePosition(ctx, domain, position); err != nil {
		slog.Error("failed to cache position", "error", err.Error(), "domain", domain)
	}
}

func (m *Monitor) isCachePopulated(ctx context.Context, domain string, lastPos uint64) bool {
	result, err := m.cache.IsCachePopulated(ctx, domain, lastPos)
	if err != nil {
		slog.Error("failed to check if cache is populated", "error", err.Error(), "domain", domain)
		return false
	}
	return result
}

func (m *Monitor) recordIssuanceMetrics(domain string, issuances []api.Issuance) {
	for _, issuance := range issuances {
		m.metrics.RecordCertificate(domain, issuance)
	}
}

func (m *Monitor) checkIssuances(ctx context.Context, dc config.DomainConfig, c api.CertspotterClient, mailSender mailer.Mailer) error {
	key := getDomainConfigName(dc.Name)
	currentPosition := m.position.GetUint64(key)
	offset := currentPosition
	ctx, cancel := context.WithDeadline(ctx, time.Now().Add(10*time.Second))
	defer cancel()
	if !m.isCachePopulated(ctx, dc.Name, currentPosition) {
		offset = 0
	}
	issuances, err := c.GetIssuances(dc.Name, dc.MatchWildcards, dc.IncludeSubdomains, offset)
	if err != nil {
		return err
	}
	if len(issuances) == 0 {
		slog.Info("no new issuances observed", "domain", dc.Name)
		return nil
	}

	m.cacheIssuances(ctx, dc.Name, issuances)
	m.recordIssuanceMetrics(dc.Name, issuances)

	lastIssuance := issuances[len(issuances)-1].ID
	for _, issuance := range issuances {
		if issuance.ID <= lastIssuance {
			continue
		}
		slog.Info("observed issuance", "id", issuance.ID, "names", issuance.Domains, "sha256", issuance.CertSHA256)
	}
	filterList := append(make([]string, 0), m.config.FilterConfig.Filters...)
	filterList = append(filterList, dc.Filters...)
	filterList = append(filterList, m.config.FilterConfig.PostFilters...)
	issuances, err = filter.ApplyFilters(filterList, issuances)
	if err != nil {
		slog.Info("errors encountered running filters", "error", err.Error(), "domain", dc.Name, "filters", filterList)
	}
	if len(issuances) == 0 {
		m.position.Set(key, lastIssuance)
		return nil
	}
	tplVars := mailTemplateVars{
		Domain:    dc.Name,
		Issuances: issuances,
	}
	if err := sendMail(mailSender, tplVars, m.config.MailTemplate); err != nil {
		return err
	}
	m.position.Set(key, lastIssuance)
	m.cachePosition(ctx, dc.Name, lastIssuance)
	slog.Info("done checking", "domain", dc.Name)
	return nil
}

func (m *Monitor) atomicWritePosition() error {
	filename := m.config.PositionConfig.Filename
	tmpFile, err := afero.TempFile(m.fs, filepath.Dir(filename), "position.*.toml")
	if err != nil {
		return err
	}
	if err := m.position.WriteConfigAs(tmpFile.Name()); err != nil {
		return err
	}
	fi, err := tmpFile.Stat()
	if err != nil {
		return err
	}
	if fi.Size() == 0 {
		return nil
	}
	return m.fs.Rename(tmpFile.Name(), filename)
}

func (m *Monitor) getMailSenderForDomain(dc config.DomainConfig, defaultMailSender mailer.Mailer) mailer.Mailer {
	if dc.Mailer == "" {
		return defaultMailSender
	}
	domainMailer := m.config.GetMailer(dc.Mailer)
	if err := domainMailer.Init(); err != nil {
		slog.Error("could not initialize domain mailer, using default", "error", err.Error(), "domain", dc.Name)
		return defaultMailSender
	}
	return domainMailer
}

func (m *Monitor) Run(ctx context.Context) error {
	if err := m.init(); err != nil {
		return err
	}
	defaultMailSender := m.config.GetMailer(m.config.AlertConfig.Mailer)
	if err := defaultMailSender.Init(); err != nil {
		return err
	}
	csp := api.CertspotterClient{
		Endpoint: m.config.Endpoint,
		Token:    m.config.Token,
	}
	var checkErr error
	for _, dc := range m.config.Domains {
		mailSender := m.getMailSenderForDomain(dc, defaultMailSender)
		if err := m.checkIssuances(ctx, dc, csp, mailSender); err != nil {
			slog.Error("could not check issuances", "error", err.Error(), "domain", dc.Name)
			checkErr = ErrCheckIssuances
		}
	}
	return errors.Join(checkErr, m.atomicWritePosition())
}
