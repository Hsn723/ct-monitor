package cmd

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Hsn723/ct-monitor/config"
	"github.com/Hsn723/ct-monitor/metrics"
	"github.com/Hsn723/ct-monitor/monitor"
	"github.com/Hsn723/ct-monitor/server"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

type app struct {
	fs         afero.Fs
	monitor    monitor.IMonitor
	configFile string
}

type service struct {
	server *http.Server
	name   string
	cert   string
	key    string
}

var (
	version string
	commit  string
	date    string
	builtBy string
)

// RootCmd returns the root command.
func (a *app) RootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "ct-monitor",
		Short:         "ct-monitor queries the certspotter API for new certificate issuances",
		RunE:          a.runRoot,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.Flags().StringVarP(&a.configFile, "config", "c", config.DefaultConfigFile, "path to configuration file")
	return cmd
}

func init() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	slog.SetDefault(logger)
}

func (a *app) startService(ctx context.Context, svc service) error {
	slog.InfoContext(ctx, "starting server", "name", svc.name, "address", svc.server.Addr, "tls.crt", svc.cert, "tls.key", svc.key)
	errCh := make(chan error, 1)
	go func() {
		if svc.cert != "" && svc.key != "" {
			if err := svc.server.ListenAndServeTLS(svc.cert, svc.key); err != nil && err != http.ErrServerClosed {
				slog.ErrorContext(ctx, "server failed", "name", svc.name, "error", err.Error())
				errCh <- err
			}
		} else {
			if err := svc.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				slog.ErrorContext(ctx, "server failed", "name", svc.name, "error", err.Error())
				errCh <- err
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}

func (a *app) stopServices(ctx context.Context, svcs []service) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, svc := range svcs {
		slog.InfoContext(ctx, "shutting down server", "name", svc.name)
		if err := svc.server.Shutdown(ctx); err != nil {
			slog.ErrorContext(ctx, "failed to shutdown server", "name", svc.name, "error", err.Error())
		}
	}
}

func (a *app) setupServices(conf *config.Config) []service {
	var svcs []service
	if conf.ListenPort > 0 {
		addr := net.JoinHostPort("0.0.0.0", strconv.FormatUint(uint64(conf.ListenPort), 10))
		srv := server.NewServer(addr, a.fs, conf.CacheConfig, slog.Default())
		svcs = append(svcs, service{
			server: srv,
			name:   "api",
			cert:   conf.ServerCert,
			key:    conf.ServerKey,
		})
	}
	if conf.MetricsPort > 0 {
		addr := net.JoinHostPort("0.0.0.0", strconv.FormatUint(uint64(conf.MetricsPort), 10))
		srv := metrics.NewMetricsServer(addr)
		svcs = append(svcs, service{
			server: srv,
			name:   "metrics",
			cert:   conf.MetricsCert,
			key:    conf.MetricsKey,
		})
	}
	return svcs
}

func (a *app) runRoot(cmd *cobra.Command, _ []string) error {
	rootCtx := cmd.Context()
	slog.Info("ct-monitor", "version", version, "commit", commit, "date", date, "built_by", builtBy)
	conf, err := config.Load(a.fs, a.configFile)
	if err != nil {
		return err
	}
	slog.Info("loaded configuration", "config", a.configFile)
	if a.monitor == nil {
		a.monitor = monitor.NewMonitor(conf, a.fs)
	}
	if !conf.Daemon {
		return a.monitor.Run(rootCtx)
	}
	slog.Info("running in daemon mode")
	svcs := a.setupServices(conf)
	group, ctx := errgroup.WithContext(rootCtx)
	for _, svc := range svcs {
		group.Go(func() error {
			return a.startService(ctx, svc)
		})
	}
	tick := time.NewTicker(time.Duration(conf.ScanInterval) * time.Second)
	for {
		select {
		case <-rootCtx.Done():
			slog.Info("shutting down")
			a.stopServices(rootCtx, svcs)
			return rootCtx.Err()
		case <-tick.C:
			if err := a.monitor.Run(rootCtx); err != nil {
				slog.Error("monitor run failed", "error", err.Error())
			}
			slog.Info("monitor run completed")
		}
	}
}

// Execute runs the root command.
func Execute() {
	app := &app{
		fs: afero.NewOsFs(),
	}
	if err := app.RootCmd().Execute(); err != nil {
		slog.Error("ct-monitor encountered an error", "error", err.Error())
		os.Exit(1)
	}
}
