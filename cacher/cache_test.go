//go:build test
// +build test

package cacher

import (
	"context"
	"testing"
	"time"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/Hsn723/ct-monitor/config"
	"github.com/alicebob/miniredis/v2"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

const (
	testDomain = "example.com"
)

func testNewKVSCacher(t *testing.T) *KVSCacher {
	t.Helper()
	kvs := miniredis.RunT(t)
	fs := afero.NewMemMapFs()
	config := config.CacheConfig{
		Addresses: []string{kvs.Addr()},
		DB:        0,
		TLS:       false,
	}
	cacher, err := NewKVSCacher(fs, config)
	assert.NoError(t, err)
	return cacher
}

func TestSavePosition(t *testing.T) {
	t.Parallel()
	cacher := testNewKVSCacher(t)
	ctx := context.TODO()
	position := uint64(12345)
	err := cacher.SavePosition(ctx, testDomain, position)
	assert.NoError(t, err)

	retrievedPosition, err := cacher.RetrievePosition(ctx, testDomain)
	assert.NoError(t, err)
	assert.Equal(t, position, retrievedPosition)
}

func TestRetrievePosition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		initialContents  map[string]string
		errFunc          assert.ErrorAssertionFunc
		title            string
		expectedPosition uint64
	}{
		{
			title: "ExistingPosition",
			initialContents: map[string]string{
				testDomain: "12345",
			},
			expectedPosition: 12345,
			errFunc:          assert.NoError,
		},
		{
			title:            "NonExistingPosition",
			expectedPosition: 0,
			errFunc: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorContains(t, err, "valkey nil message")
			},
		},
		{
			title: "DifferentDomain",
			initialContents: map[string]string{
				"otherdomain.com": "67890",
			},
			expectedPosition: 0,
			errFunc: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorContains(t, err, "valkey nil message")
			},
		},
		{
			title: "IllegalStoredValue",
			initialContents: map[string]string{
				testDomain: "twenty-three",
			},
			expectedPosition: 0,
			errFunc:          assert.Error,
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			ctx := context.TODO()
			for domain, position := range tc.initialContents {
				cmd := cacher.client.B().Set().Key(positionPrefix + domain).Value(position).Build()
				assert.NoError(t, cacher.client.Do(ctx, cmd).Error())
			}
			retrievedPosition, err := cacher.RetrievePosition(ctx, testDomain)
			tc.errFunc(t, err)
			assert.Equal(t, tc.expectedPosition, retrievedPosition)
		})
	}
}

func TestComputeScore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		errFunc  assert.ErrorAssertionFunc
		title    string
		notAfter string
		expected float64
	}{
		{
			title:    "ValidDate",
			notAfter: "2026-03-21T23:59:59Z",
			expected: 1774137599,
			errFunc:  assert.NoError,
		},
		{
			title:    "InvalidDate",
			notAfter: "hoge",
			expected: 0,
			errFunc:  assert.Error,
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			score, err := cacher.computeScore(tc.notAfter)
			tc.errFunc(t, err)
			assert.Equal(t, tc.expected, score)
		})
	}
}

func TestGCIssuances(t *testing.T) {
	t.Parallel()
	cacher := testNewKVSCacher(t)
	ctx := context.TODO()
	key := issuancePrefix + testDomain

	expiredScore, err := cacher.computeScore("2020-01-01T00:00:00Z")
	assert.NoError(t, err)
	validScore, err := cacher.computeScore(time.Now().Add(24 * time.Hour).Format(time.RFC3339))
	assert.NoError(t, err)
	cmd := cacher.client.B().Zadd().Key(key).ScoreMember().ScoreMember(expiredScore, "expired").ScoreMember(validScore, "valid").Build()
	assert.NoError(t, cacher.client.Do(ctx, cmd).Error())
	err = cacher.gcIssuances(ctx, issuancePrefix+testDomain)
	assert.NoError(t, err)
	cmd = cacher.client.B().Zrange().Key(key).Min("-inf").Max("+inf").Byscore().Build()
	resp := cacher.client.Do(ctx, cmd)
	assert.NoError(t, resp.Error())
	members, err := resp.AsStrSlice()
	assert.NoError(t, err)
	assert.Equal(t, []string{"valid"}, members)
}

func TestSaveIssuances(t *testing.T) {
	t.Parallel()
	cases := []struct {
		errFunc   assert.ErrorAssertionFunc
		title     string
		issuances []api.Issuance
	}{
		{
			title: "ValidIssuances",
			issuances: []api.Issuance{
				{ID: 1, NotAfter: time.Now().Add(24 * time.Hour).Format(time.RFC3339)},
				{ID: 2, NotAfter: time.Now().Add(48 * time.Hour).Format(time.RFC3339)},
			},
			errFunc: assert.NoError,
		},
		{
			title: "InvalidIssuance",
			issuances: []api.Issuance{
				{ID: 1, NotAfter: "invalid-date"},
			},
			errFunc: assert.Error,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			ctx := context.TODO()
			err := cacher.SaveIssuances(ctx, testDomain, tc.issuances)
			tc.errFunc(t, err)
		})
	}
}

func TestRetrieveIssuances(t *testing.T) {
	t.Parallel()
	cases := []struct {
		initialContents   map[string][]string
		errFunc           assert.ErrorAssertionFunc
		title             string
		expectedIssuances []api.Issuance
	}{
		{
			title: "ExistingIssuances",
			initialContents: map[string][]string{
				testDomain: {
					"{\"id\":\"1\",\"not_after\":\"" + time.Now().Add(24*time.Hour).Format(time.RFC3339) + "\"}",
					"{\"id\":\"2\",\"not_after\":\"" + time.Now().Add(48*time.Hour).Format(time.RFC3339) + "\"}",
				},
				"example.net": {
					"{\"id\":\"3\",\"not_after\":\"" + time.Now().Add(72*time.Hour).Format(time.RFC3339) + "\"}",
				},
			},
			expectedIssuances: []api.Issuance{
				{ID: 1, NotAfter: time.Now().Add(24 * time.Hour).Format(time.RFC3339)},
				{ID: 2, NotAfter: time.Now().Add(48 * time.Hour).Format(time.RFC3339)},
			},
			errFunc: assert.NoError,
		},
		{
			title:           "NoExistingIssuances",
			initialContents: map[string][]string{},
			errFunc:         assert.NoError,
		},
		{
			title: "InvalidStoredIssuance",
			initialContents: map[string][]string{
				testDomain: {
					"invalid-json",
				},
			},
			errFunc: assert.Error,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			ctx := context.TODO()
			for domain, issuances := range tc.initialContents {
				cmd := cacher.client.B().Zadd().Key(issuancePrefix + domain).ScoreMember()
				for i, issuance := range issuances {
					cmd.ScoreMember(float64(i), issuance)
				}
				err := cacher.client.Do(ctx, cmd.Build()).Error()
				assert.NoError(t, err)
			}
			retrievedIssuances, err := cacher.RetrieveIssuances(ctx, testDomain)
			tc.errFunc(t, err)
			assert.Equal(t, tc.expectedIssuances, retrievedIssuances)
		})
	}
}

func TestRetrieveAllIssuances(t *testing.T) {
	t.Parallel()
	cases := []struct {
		initialContents   map[string][]string
		errFunc           assert.ErrorAssertionFunc
		title             string
		expectedIssuances map[string][]api.Issuance
	}{
		{
			title: "ExistingIssuances",
			initialContents: map[string][]string{
				testDomain: {
					"{\"id\":\"1\",\"not_after\":\"" + time.Now().Add(24*time.Hour).Format(time.RFC3339) + "\"}",
					"{\"id\":\"2\",\"not_after\":\"" + time.Now().Add(48*time.Hour).Format(time.RFC3339) + "\"}",
				},
				"example.net": {
					"{\"id\":\"3\",\"not_after\":\"" + time.Now().Add(72*time.Hour).Format(time.RFC3339) + "\"}",
				},
			},
			expectedIssuances: map[string][]api.Issuance{
				testDomain: {
					{ID: 1, NotAfter: time.Now().Add(24 * time.Hour).Format(time.RFC3339)},
					{ID: 2, NotAfter: time.Now().Add(48 * time.Hour).Format(time.RFC3339)},
				},
				"example.net": {
					{ID: 3, NotAfter: time.Now().Add(72 * time.Hour).Format(time.RFC3339)},
				},
			},
			errFunc: assert.NoError,
		},
		{
			title:             "NoExistingIssuances",
			initialContents:   map[string][]string{},
			expectedIssuances: map[string][]api.Issuance{},
			errFunc:           assert.NoError,
		},
		{
			title: "InvalidStoredIssuance",
			initialContents: map[string][]string{
				testDomain: {
					"invalid-json",
				},
			},
			errFunc: assert.Error,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			ctx := context.TODO()
			for domain, issuances := range tc.initialContents {
				cmd := cacher.client.B().Zadd().Key(issuancePrefix + domain).ScoreMember()
				for i, issuance := range issuances {
					cmd.ScoreMember(float64(i), issuance)
				}
				err := cacher.client.Do(ctx, cmd.Build()).Error()
				assert.NoError(t, err)
			}
			retrievedIssuances, err := cacher.RetrieveAllIssuances(ctx)
			tc.errFunc(t, err)
			assert.Equal(t, tc.expectedIssuances, retrievedIssuances)
		})
	}
}

func TestIsCachePopulated(t *testing.T) {
	t.Parallel()
	cases := []struct {
		initialPosition uint64
		errFunc         assert.ErrorAssertionFunc
		title           string
		lastPos         uint64
		expected        bool
	}{
		{
			title:           "CachePopulated",
			initialPosition: 12345,
			lastPos:         12345,
			expected:        true,
			errFunc:         assert.NoError,
		},
		{
			title:           "CacheNotPopulated",
			initialPosition: 12345,
			lastPos:         67890,
			expected:        false,
			errFunc:         assert.NoError,
		},
		{
			title:           "NoInitialPosition",
			initialPosition: 0,
			lastPos:         12345,
			expected:        false,
			errFunc: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorContains(t, err, "valkey nil message")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			cacher := testNewKVSCacher(t)
			ctx := context.TODO()
			if tc.initialPosition > 0 {
				err := cacher.SavePosition(ctx, testDomain, tc.initialPosition)
				assert.NoError(t, err)
			}

			result, err := cacher.IsCachePopulated(ctx, testDomain, tc.lastPos)
			tc.errFunc(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}
