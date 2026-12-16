package filter

import (
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
)

const (
	pluginTimeout = 10 * time.Second
)

// Config represents a filter plugin configuration.
type Config struct {
	// Path is the path to the filter plugin.
	Path string `mapstructure:"path"`
	// Stage indicates at which stage (pre or post) the filter should be applied.
	// By default, filters are applied in the pre stage.
	// The stage is ignored if the filter is specified in the domain configuration.
	Stage Stage `mapstructure:"stage"`
	// CAFile is the path to the CA certificate file for custom CA certificates.
	CAFile string `mapstructure:"ca_file"`
	// CertFile is the path to the client certificate file for the filter plugin connection.
	CertFile string `mapstructure:"cert_file"`
	// KeyFile is the path to the client key file for the filter plugin connection.
	KeyFile string `mapstructure:"key_file"`
	// TLS indicates whether to use TLS for the filter plugin connection.
	TLS bool `mapstructure:"tls"`
}

type Stage string

const (
	// PreStage indicates that the filter should be applied before any other filters.
	PreStage Stage = "pre"
	// PostStage indicates that the filter should be applied after all other filters.
	PostStage Stage = "post"
)

func BuildFilterList(globalFilters, domainFilters []Config) []Config {
	filters := make([]Config, 0, len(globalFilters)+len(domainFilters))
	postFilters := make([]Config, 0)
	for _, f := range globalFilters {
		switch f.Stage {
		case "", PreStage:
			filters = append(filters, f)
		case PostStage:
			postFilters = append(postFilters, f)
		}
	}
	filters = append(filters, domainFilters...)
	filters = append(filters, postFilters...)
	return filters
}

// ApplyFilters runs the filter plugins and returns the resulting issuances.
// Plugin errors are ignored. It is up to the plugin to log them appropriately.
func ApplyFilters(filters []Config, issuances []api.Issuance) ([]api.Issuance, error) {
	res := issuances
	for _, fc := range filters {
		r, err := applyFilter(fc, res)
		if err != nil {
			return res, err
		}
		res = r
	}
	return res, nil
}

func applyFilter(fc Config, issuances []api.Issuance) ([]api.Issuance, error) {
	filter := getFilter(fc)
	return filter.Filter(issuances)
}

func getFilter(fc Config) IssuanceFilter {
	switch {
	case isLuaFilter(fc.Path):
		return NewLuaIssuanceFilter(fc)
	case isRemoteRPCFilter(fc.Path):
		return NewRemoteRPCIssuanceFilter(fc)
	case isGRPCFilter(fc.Path):
		return NewGRPCIssuanceFilter(fc)
	default:
		return NewLocalRPCIssuanceFilter(fc)
	}
}
