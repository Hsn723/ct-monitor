package filter

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/rpc"
	"os"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/hashicorp/go-plugin"
)

var (
	HandshakeConfig = plugin.HandshakeConfig{
		ProtocolVersion:  1,
		MagicCookieKey:   "CT_MONITOR_PLUGIN",
		MagicCookieValue: "issuance_filter",
	}
	PluginKey = "issuance"
	PluginMap = map[string]plugin.Plugin{
		PluginKey: &IssuanceFilterPlugin{},
	}
)

// IssuanceFilter is the interface exposed as a plugin.
type IssuanceFilter interface {
	Filter(is []api.Issuance) ([]api.Issuance, error)
}

// IssuanceFilterRPC is a plugin implementation over RPC.
type IssuanceFilterRPCClient struct {
	client *rpc.Client
}

func (f *IssuanceFilterRPCClient) Filter(is []api.Issuance) ([]api.Issuance, error) {
	var resp []api.Issuance
	err := f.client.Call("Plugin.Filter", is, &resp)
	return resp, err
}

// IssuanceFilterRPCServer is the RPC server that IssuanceFilterRPC talks to.
type IssuanceFilterRPCServer struct {
	Impl IssuanceFilter
}

func (s *IssuanceFilterRPCServer) Filter(is []api.Issuance, resp *[]api.Issuance) error {
	r, err := s.Impl.Filter(is)
	*resp = r
	return err
}

// IssuanceFilterPlugin us an implementation of plugin.Plugin.
type IssuanceFilterPlugin struct {
	Impl IssuanceFilter
}

func (p *IssuanceFilterPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &IssuanceFilterRPCServer{Impl: p.Impl}, nil
}

func (*IssuanceFilterPlugin) Client(_ *plugin.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &IssuanceFilterRPCClient{client: c}, nil
}

// ServeRemoteRPC serves the IssuanceFilter over RPC on the given listener.
// Remote plugin authors can use this to serve their plugin over RPC. The implementation of the IssuanceFilter is provided by the caller.
func ServeRemoteRPC(impl IssuanceFilter, ln net.Listener) error {
	srv := rpc.NewServer()
	if err := srv.RegisterName("Plugin", &IssuanceFilterRPCServer{Impl: impl}); err != nil {
		return err
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go srv.ServeConn(conn)
	}
}

func loadCertPool(caFile string) (*x509.CertPool, error) {
	certPool := x509.NewCertPool()
	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	if ok := certPool.AppendCertsFromPEM(caCert); !ok {
		return nil, fmt.Errorf("failed to append CA certificate from %s", caFile)
	}
	return certPool, nil
}

func getTLSConfig(fc Config) (*tls.Config, error) {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS13}
	if fc.CAFile != "" {
		certPool, err := loadCertPool(fc.CAFile)
		if err != nil {
			return nil, err
		}
		tlsConfig.RootCAs = certPool
	}
	if fc.CertFile != "" && fc.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(fc.CertFile, fc.KeyFile)
		if err != nil {
			return nil, err
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	return tlsConfig, nil
}
