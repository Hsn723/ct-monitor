package cmd

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Hsn723/ct-monitor/config"
	"github.com/Hsn723/ct-monitor/metrics"
	"github.com/Hsn723/ct-monitor/monitor"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

type app struct {
	fs         afero.Fs
	monitor    monitor.IMonitor
	configFile string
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
	if conf.MetricsPort > 0 {
		addr := net.JoinHostPort("0.0.0.0", strconv.FormatUint(uint64(conf.MetricsPort), 10))
		srv := metrics.NewMetricsServer(addr)
		go func() {
			slog.Info("starting metrics server", "address", addr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				slog.Error("metrics server failed", "error", err.Error())
			}
		}()
		go func() {
			<-rootCtx.Done()
			slog.Info("shutting down metrics server")
			if err := srv.Close(); err != nil {
				slog.Error("failed to close metrics server", "error", err.Error())
			}
		}()
	}
	tick := time.NewTicker(time.Duration(conf.ScanInterval) * time.Second)
	for {
		select {
		case <-rootCtx.Done():
			slog.Info("shutting down")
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
