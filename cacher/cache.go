//go:generate mockgen -source=$GOFILE -package=mock_$GOPACKAGE -destination=../mock/$GOPACKAGE/$GOFILE
package cacher

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/config"
	"github.com/spf13/afero"
	"github.com/valkey-io/valkey-go"
)

const (
	issuancePrefix = "issuances:"
	positionPrefix = "position:"
)

// ICacher defines the interface for caching positions and issuances.
type ICacher interface {
	IsCachePopulated(ctx context.Context, domain string, position uint64) (bool, error)
	SavePosition(ctx context.Context, domain string, position uint64) error
	RetrievePosition(ctx context.Context, domain string) (uint64, error)
	SaveIssuances(ctx context.Context, domain string, issuances []api.Issuance) error
	RetrieveIssuances(ctx context.Context, domain string) ([]api.Issuance, error)
	RetrieveAllIssuances(ctx context.Context) (map[string][]api.Issuance, error)
}

// NoOpCacher is a no-op implementation of the ICacher interface.
type NoOpCacher struct{}

func (n *NoOpCacher) IsCachePopulated(_ context.Context, _ string, _ uint64) (bool, error) {
	return true, nil
}

func (n *NoOpCacher) SaveIssuances(_ context.Context, _ string, _ []api.Issuance) error {
	return nil
}

func (n *NoOpCacher) RetrieveIssuances(_ context.Context, _ string) ([]api.Issuance, error) {
	return nil, nil
}

func (n *NoOpCacher) RetrieveAllIssuances(_ context.Context) (map[string][]api.Issuance, error) {
	return nil, nil
}

func (n *NoOpCacher) RetrievePosition(_ context.Context, _ string) (uint64, error) {
	return 0, nil
}

func (n *NoOpCacher) SavePosition(_ context.Context, _ string, _ uint64) error {
	return nil
}

// KVSCacher is an implementation of the ICacher interface using Valkey.
type KVSCacher struct {
	fs     afero.Fs
	client valkey.Client
}

// IsCachePopulated checks if the cache is populated for a given domain and position.
func (c *KVSCacher) IsCachePopulated(ctx context.Context, domain string, position uint64) (bool, error) {
	pos, err := c.RetrievePosition(ctx, domain)
	if err != nil {
		return false, err
	}
	return pos == position, nil
}

// SavePosition saves the position for a given domain in the cache.
func (c *KVSCacher) SavePosition(ctx context.Context, domain string, position uint64) error {
	key := positionPrefix + domain
	cmd := c.client.B().Set().Key(key).Value((fmt.Sprintf("%d", position))).Build()
	resp := c.client.Do(ctx, cmd)
	return resp.Error()
}

// RetrievePosition retrieves the position for a given domain from the cache.
func (c *KVSCacher) RetrievePosition(ctx context.Context, domain string) (uint64, error) {
	key := positionPrefix + domain
	cmd := c.client.B().Get().Key(key).Build()
	resp := c.client.Do(ctx, cmd)
	if resp.Error() != nil {
		return 0, resp.Error()
	}
	return resp.AsUint64()
}

func (c *KVSCacher) computeScore(notAfter string) (float64, error) {
	t, err := time.Parse(time.RFC3339, notAfter)
	if err != nil {
		return 0, err
	}
	return float64(t.Unix()), nil
}

// gcIssuances removes expired issuances from the cache.
func (c *KVSCacher) gcIssuances(ctx context.Context, key string) error {
	score, err := c.computeScore(time.Now().Format(time.RFC3339))
	if err != nil {
		return err
	}
	cmd := c.client.B().Zremrangebyscore().Key(key).Min("-inf").Max(fmt.Sprintf("%f", score)).Build()
	resp := c.client.Do(ctx, cmd)
	return resp.Error()
}

// SaveIssuances saves a list of issuances for a given domain in the cache.
func (c *KVSCacher) SaveIssuances(ctx context.Context, domain string, issuances []api.Issuance) error {
	key := issuancePrefix + domain
	cmd := c.client.B().Zadd().Key(key).ScoreMember()

	for _, issuance := range issuances {
		data, err := json.Marshal(issuance)
		if err != nil {
			return err
		}
		score, err := c.computeScore(issuance.NotAfter)
		if err != nil {
			return err
		}
		cmd = cmd.ScoreMember(score, string(data))
	}
	resp := c.client.Do(ctx, cmd.Build())
	if resp.Error() != nil {
		return resp.Error()
	}
	return c.gcIssuances(ctx, key)
}

// RetrieveIssuances retrieves a list of issuances for a given domain from the cache.
func (c *KVSCacher) RetrieveIssuances(ctx context.Context, domain string) ([]api.Issuance, error) {
	key := issuancePrefix + domain
	cmd := c.client.B().Zrange().Key(key).Min("-inf").Max("+inf").Byscore().Build()
	resp := c.client.Do(ctx, cmd)
	if resp.Error() != nil {
		return nil, resp.Error()
	}
	members, err := resp.AsStrSlice()
	if err != nil {
		return nil, err
	}
	var issuances []api.Issuance
	for _, member := range members {
		var issuance api.Issuance
		if err := json.Unmarshal([]byte(member), &issuance); err != nil {
			return nil, err
		}
		issuances = append(issuances, issuance)
	}
	return issuances, nil
}

// RetrieveAllIssuances retrieves all issuances for all domains from cache.
func (c *KVSCacher) RetrieveAllIssuances(ctx context.Context) (map[string][]api.Issuance, error) {
	cursor := uint64(0)
	var keys []string
	for stop := false; !stop; stop = cursor == 0 {
		cmd := c.client.B().Scan().Cursor(cursor).Match(issuancePrefix + "*").Count(100).Build()
		resp := c.client.Do(ctx, cmd)
		res, err := resp.AsScanEntry()
		if err != nil {
			return nil, err
		}
		keys = append(keys, res.Elements...)
		cursor = res.Cursor
	}
	var allIssuances = make(map[string][]api.Issuance)
	for _, key := range keys {
		domain := key[len(issuancePrefix):]
		issuances, err := c.RetrieveIssuances(ctx, domain)
		if err != nil {
			return nil, err
		}
		allIssuances[domain] = issuances
	}
	return allIssuances, nil
}

func (c *KVSCacher) loadCertPool(caFile string) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	caCert, err := afero.ReadFile(c.fs, caFile)
	if err != nil {
		return nil, err
	}
	if ok := pool.AppendCertsFromPEM(caCert); !ok {
		return nil, fmt.Errorf("failed to load CA certificate from %s", caFile)
	}
	return pool, nil
}

// NewKVSCacher creates a new KVSCacher instance with the provided configuration.
func NewKVSCacher(fs afero.Fs, config config.CacheConfig) (*KVSCacher, error) {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
	}
	cacher := &KVSCacher{
		fs: fs,
	}
	if config.CAFile != "" {
		pool, err := cacher.loadCertPool(config.CAFile)
		if err != nil {
			return nil, err
		}
		tlsConfig.RootCAs = pool
	}
	opts := valkey.ClientOption{
		InitAddress:  config.Addresses,
		Username:     config.Username,
		Password:     config.Password,
		SelectDB:     config.DB,
		DisableCache: true,
	}
	if config.TLS {
		opts.TLSConfig = tlsConfig
	}
	client, err := valkey.NewClient(opts)
	if err != nil {
		return nil, err
	}
	cacher.client = client
	return cacher, nil
}
