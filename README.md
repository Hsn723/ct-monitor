# ct-monitor

[![GoDoc](https://godoc.org/github.com/Hsn723/ct-monitor?status.svg)](https://godoc.org/github.com/Hsn723/ct-monitor) [![Go Report Card](https://goreportcard.com/badge/github.com/Hsn723/ct-monitor)](https://goreportcard.com/report/github.com/Hsn723/ct-monitor) ![GitHub tag (latest SemVer)](https://img.shields.io/github/v/tag/Hsn723/ct-monitor?label=latest%20version)


Queries [Cert Spotter](https://sslmate.com/certspotter/) for new certificate issuances. When new certificate issuances are found, an email report is sent. Currently supported email providers: [SendGrid](https://sendgrid.com/), [Amazon SES](https://aws.amazon.com/ses/), SMTP.

## Usage

```sh
Usage:
  ct-monitor [flags]

Flags:
  -c, --config string     path to configuration file (default "/etc/ct-monitor/config.toml")
  -h, --help              help for ct-monitor
```

## Plugins

Custom plugins can be specified to filter issuances or perform any extra work with the issuances detected. For instance, you may want to get certificate issuances for `example.com` including wildcard and subdomains, but ignore issuances for the `dev.example.com` subdomain only. Better yet, you can use plugins to implement your own mailer or send notifications to Slack instead of using the built-in mailer.

Plugins can be configured in three different places and are executed in that order:

- globally via the `filter_config.filters` setting
- per-domain via the `domain.filters` setting
- globally via the `filter_config.post_filters` setting

A plugin simply needs to implement the `IssuanceFilter` interface. The following plugin types are supported:

- Lua plugins (`*.lua`)
- Local RPC plugins (hashicorp/go-plugin)
- Remote RPC plugins (`tcp://...`, `unix://...`)
- gRPC plugins (`grpc://...`, `grpcs://...`)

### go-plugin example

This plugin simply prints out the number of issuances and otherwise does not modify the slice of Issuance objects.

```go
package main

import (
	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/filter"
	"github.com/hashicorp/go-plugin"
)

type sampleFilter struct{}

func (sampleFilter) Filter(is []api.Issuance) ([]api.Issuance, error) {
	return is, nil
}

func main() {
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: filter.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			filter.PluginKey: &filter.IssuanceFilterPlugin{Impl: &sampleFilter{}},
		},
	})
}
```

For more detailed examples, refer to the documentation of [HashiCorp's go-plugin](https://github.com/hashicorp/go-plugin).

### Lua Plugins

Entries in `filters` whose path ends in `.lua` are run as Lua scripts instead of go-plugin executables, so plugins can be added or changed without requiring compilation. The script must define a global `filter` function. It receives the list of issuances as a table and must return a table with the issuances to be kept.

For instance, this plugin ignores issuances for the `dev.example.com` subdomain:

```lua
function filter(issuances)
	local res = {}
	for _, i in ipairs(issuances) do
		if name == "dev.example.com" then keep = false end
	end
	if keep then table.insert(res, i) end
	end
	return res
end
```

Like go-plugin errors, errors in a Lua script are logged and the issuances are left unchanged, so a broken script never silently drops alerts. Returning `nil` or anything other than a table is an error; return an empty table to drop everything.

## Example config

```toml
[alert_config]
    mailer_config = "sendgrid"

[sendgrid]
    from = "me@example.com"
    to = "me@example.com"
    apiKey = "your-api-key"

[position_config]
    filename = "/var/log/ct-monitor/positions.toml"
```

For more details, check the documentation.

## Daemon mode

In daemon mode, instead of running once ct-monitor keeps scanning for new CT logs periodically until it is stopped. Furthermore, in daemon mode an API and metrics servers are provided. The API server can return cached issuance data when ct-monitor is configured with a caching backend.

### Example config

```toml
listen_port = 8000
metrics_port = 8080

[cache_config]
    username = "hoge"
    password = "hige"
    db = 1
    addresses = ["redis.example.com"]
    ca_file = "/path/to/ca.crt"
```

### API

If the `Accept` header is `text/html` a rendered HTML response is returned, otherwise an `application/json` is returned.

#### /v1/domain/{domain}

Returns cached issuance data for the given domain.

#### /v1/fingerprint/{fingerprint}

Returns cached issuance data for the given fingerprint.

#### /v1/id/{id}

Returns cache issuance data for the given id.
