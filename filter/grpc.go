package filter

import (
	"context"
	"net/url"
	"slices"

	api "github.com/Hsn723/ct-monitor/api/v1"
	pb "github.com/Hsn723/ct-monitor/api/v1/filterpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	grpcSchemes = []string{
		"grpc",
		"grpcs",
	}
)

// GRPCIssuanceFilter is a gRPC implementation of the IssuanceFilter interface.
type GRPCIssuanceFilter struct {
	scheme string
	target string
	config Config
}

func (f *GRPCIssuanceFilter) Filter(issuances []api.Issuance) ([]api.Issuance, error) {
	creds := insecure.NewCredentials()
	if f.scheme == "grpcs" || f.config.TLS {
		tlsConfig, err := getTLSConfig(f.config)
		if err != nil {
			return issuances, err
		}
		creds = credentials.NewTLS(tlsConfig)
	}
	conn, err := grpc.NewClient(f.target, grpc.WithTransportCredentials(creds))
	if err != nil {
		return issuances, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), pluginTimeout)
	defer cancel()

	resp, err := pb.NewIssuanceFilterClient(conn).Filter(ctx, &pb.FilterRequest{Issuances: api.IssuancesToProto(issuances)})
	if err != nil {
		return issuances, err
	}
	return api.IssuancesFromProto(resp.GetIssuances()), nil
}

func NewGRPCIssuanceFilter(fc Config) *GRPCIssuanceFilter {
	if !isGRPCFilter(fc.Path) {
		return nil
	}
	u, err := url.Parse(fc.Path)
	if err != nil {
		return nil
	}
	return &GRPCIssuanceFilter{
		scheme: u.Scheme,
		target: u.Host,
		config: fc,
	}
}

func isGRPCFilter(name string) bool {
	u, err := url.Parse(name)
	if err != nil {
		return false
	}
	return slices.Contains(grpcSchemes, u.Scheme)
}
