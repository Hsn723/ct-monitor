package filter

import (
	"net"
	"net/rpc"
	"net/url"
	"os/exec"
	"slices"
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/hashicorp/go-plugin"
)

var (
	remoteRPCSchemes = []string{
		"tcp",
		"unix",
	}
)

type LocalRPCIssuanceFilter struct {
	command string
}

func (f *LocalRPCIssuanceFilter) Filter(issuances []api.Issuance) ([]api.Issuance, error) {
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  HandshakeConfig,
		Plugins:          PluginMap,
		Cmd:              exec.Command(f.command),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolNetRPC},
		StartTimeout:     pluginTimeout,
		Managed:          true,
	})
	defer client.Kill()

	rpcClient, err := client.Client()
	if err != nil {
		return issuances, err
	}

	raw, err := rpcClient.Dispense(PluginKey)
	if err != nil {
		return issuances, err
	}

	issuanceFilter := raw.(IssuanceFilter)
	return issuanceFilter.Filter(issuances)
}

func NewLocalRPCIssuanceFilter(command string) *LocalRPCIssuanceFilter {
	return &LocalRPCIssuanceFilter{command: command}
}

type RemoteRPCIssuanceFilter struct {
	network string
	address string
}

func (f *RemoteRPCIssuanceFilter) Filter(issuances []api.Issuance) ([]api.Issuance, error) {
	d := &net.Dialer{Timeout: pluginTimeout}
	conn, err := d.Dial(f.network, f.address)
	if err != nil {
		return issuances, err
	}
	if err := conn.SetDeadline(time.Now().Add(pluginTimeout)); err != nil {
		conn.Close()
		return issuances, err
	}
	client := rpc.NewClient(conn)
	defer client.Close()

	return (&IssuanceFilterRPCClient{client: client}).Filter(issuances)
}

func NewRemoteRPCIssuanceFilter(address string) *RemoteRPCIssuanceFilter {
	u, err := url.Parse(address)
	if err != nil {
		return nil
	}
	var addr string
	switch u.Scheme {
	case "tcp":
		addr = u.Host
	case "unix":
		addr = u.Path
	default:
		return nil
	}
	return &RemoteRPCIssuanceFilter{
		network: u.Scheme,
		address: addr,
	}
}

func isRemoteRPCFilter(filter string) bool {
	u, err := url.Parse(filter)
	if err != nil {
		return false
	}
	return slices.Contains(remoteRPCSchemes, u.Scheme)
}
