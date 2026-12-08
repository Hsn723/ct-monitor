package v1

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
)

const (
	defaultParams = "?expand=dns_names&expand=issuer&expand=cert&expand=pubkey"
)

var (
	ErrorInvalidDomain = fmt.Errorf("an invalid domain name was provided")

	validate = validator.New(validator.WithRequiredStructEnabled())
)

// HTTPClient is an interface implementing for the http.Client Do function.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// CertspotterClient is a client for interacting with the certspotter API.
type CertspotterClient struct {
	Client   HTTPClient
	Endpoint string
	Token    string
}

// Issuance represents an issuance object for the certspotter API.
type Issuance struct {
	Issuer           Issuer     `json:"issuer"`
	PubKey           PubKey     `json:"pubkey"`
	Revocation       Revocation `json:"revocation"`
	NotBefore        string     `json:"not_before"`
	NotAfter         string     `json:"not_after"`
	CertDER          string     `json:"cert_der"`
	CertSHA256       string     `json:"cert_sha256"`
	PubKeySHA256     string     `json:"pubkey_sha256"`
	TBSSHA256        string     `json:"tbs_sha256"`
	ProblemReporting string     `json:"problem_reporting"`
	Domains          []string   `json:"dns_names"`
	ID               uint64     `json:"id,string"`
	Revoked          bool       `json:"revoked"`
}

// Issuer represents an issuer object for the certspotter API.
type Issuer struct {
	Operator     Operator `json:"operator"`
	Name         string   `json:"name"`
	PubKeySHA256 string   `json:"pubkey_sha256"`
	FriendlyName string   `json:"friendly_name"`
	Website      string   `json:"website"`
	CAADomains   []string `json:"caa_domains"`
}

// Revocation represents a revocation object for the certspotter API.
type Revocation struct {
	Time      string `json:"time"`
	Reason    *int   `json:"reason"`
	CheckedAt string `json:"checked_at"`
}

// Operator represents an operator object for the certspotter API.
type Operator struct {
	Name    string `json:"name"`
	Website string `json:"website"`
}

// PubKey represents a pubkey object for the certspotter API.
type PubKey struct {
	Type      string `json:"type"`
	Curve     string `json:"curve,omitempty"`
	BitLength int    `json:"bit_length,omitempty"`
}

func (c *CertspotterClient) getQueryParams(domain string, matchWildcards, includeSubdomains bool, position uint64) string {
	q := fmt.Sprintf("%s&domain=%s", defaultParams, domain)
	if position > 0 {
		q = fmt.Sprintf("%s&after=%d", q, position)
	}
	if matchWildcards {
		q += "&match_wildcards=true"
	}
	if includeSubdomains {
		q += "&include_subdomains=true"
	}
	return q
}

func (c *CertspotterClient) get(queryParams string) ([]byte, error) {
	if c.Client == nil {
		c.Client = http.DefaultClient
	}
	req, err := http.NewRequest(http.MethodGet, c.Endpoint+queryParams, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		retryAfter := res.Header.Get("Retry-After")
		return nil, fmt.Errorf("hit Cert Spotter's API limit. Retry-After: %v", retryAfter)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("undocumented status code returned by the Cert Spotter API: %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

// GetIssuances queries the certspotter API for new issuances.
func (c *CertspotterClient) GetIssuances(domain string, matchWildcards, includeSubdomains bool, position uint64) ([]Issuance, error) {
	if err := validate.Var(domain, "fqdn"); err != nil {
		return nil, ErrorInvalidDomain
	}
	queryParams := c.getQueryParams(domain, matchWildcards, includeSubdomains, position)

	body, err := c.get(queryParams)
	if err != nil {
		return nil, err
	}
	var issuances []Issuance
	if err := json.Unmarshal(body, &issuances); err != nil {
		return nil, err
	}
	return issuances, nil
}
