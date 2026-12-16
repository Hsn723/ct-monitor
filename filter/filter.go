package filter

import (
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
)

const (
	pluginTimeout = 10 * time.Second
)

// ApplyFilters runs the filter plugins and returns the resulting issuances.
// Plugin errors are ignored. It is up to the plugin to log them appropriately.
func ApplyFilters(filterPaths []string, issuances []api.Issuance) ([]api.Issuance, error) {
	res := issuances
	for _, fp := range filterPaths {
		r, err := applyFilter(fp, res)
		if err != nil {
			return res, err
		}
		res = r
	}
	return res, nil
}

func applyFilter(name string, issuances []api.Issuance) ([]api.Issuance, error) {
	filter := getFilter(name)
	return filter.Filter(issuances)
}

func getFilter(filter string) IssuanceFilter {
	switch {
	case isLuaFilter(filter):
		return NewLuaIssuanceFilter(filter)
	case isRemoteRPCFilter(filter):
		return NewRemoteRPCIssuanceFilter(filter)
	case isGRPCFilter(filter):
		return NewGRPCIssuanceFilter(filter)
	default:
		return NewLocalRPCIssuanceFilter(filter)
	}
}
