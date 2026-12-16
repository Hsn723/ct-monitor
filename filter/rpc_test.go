//go:build test
// +build test

package filter

import (
	"net"
	"testing"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoteRPCFilter(t *testing.T) {
	t.Parallel()
	cases := []dropIDTestCase{
		{
			title:     "NoFiltering",
			dropIDs:   []uint64{},
			inputIDs:  []uint64{1, 2, 3, 4, 5},
			expectIDs: []uint64{1, 2, 3, 4, 5},
		},
		{
			title:     "FilterSome",
			dropIDs:   []uint64{2, 4},
			inputIDs:  []uint64{1, 2, 3, 4, 5},
			expectIDs: []uint64{1, 3, 5},
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			defer ln.Close()

			go func() {
				_ = ServeRemoteRPC(mockFilter{dropIDs: tc.dropIDs}, ln)
			}()

			f := &RemoteRPCIssuanceFilter{
				network: "tcp",
				address: ln.Addr().String(),
			}
			input := []api.Issuance{}
			for _, id := range tc.inputIDs {
				issuance := api.Issuance{}
				issuance.ID = id
				input = append(input, issuance)
			}
			actual, err := f.Filter(input)
			assert.NoError(t, err)
			actualIDs := []uint64{}
			for _, i := range actual {
				actualIDs = append(actualIDs, i.ID)
			}
			assert.Equal(t, tc.expectIDs, actualIDs)
		})
	}
}

func TestIsRemoteRPCFilter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		address  string
		expected bool
	}{
		{
			name:     "ValidTCPAddress",
			address:  "tcp://127.0.0.1:8080",
			expected: true,
		},
		{
			name:     "ValidUnixAddress",
			address:  "unix:///tmp/filter.sock",
			expected: true,
		},
		{
			name:    "InvalidScheme",
			address: "http://example.com",
		},
		{
			name:    "InvalidAddress",
			address: "\x00",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			actual := isRemoteRPCFilter(tc.address)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNewRemoteRPCIssuanceFilter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		address        string
		expectedScheme string
		expectedAddr   string
	}{
		{
			name:           "ValidTCPAddress",
			address:        "tcp://localhost:8000",
			expectedScheme: "tcp",
			expectedAddr:   "localhost:8000",
		},
		{
			name:           "ValidUnixAddress",
			address:        "unix:///tmp/filter.sock",
			expectedScheme: "unix",
			expectedAddr:   "/tmp/filter.sock",
		},
		{
			name:    "InvalidScheme",
			address: "http://example.com",
		},
		{
			name:    "InvalidAddress",
			address: "\x00",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fc := Config{Path: tc.address}
			filter := NewRemoteRPCIssuanceFilter(fc)
			if tc.expectedScheme == "" && tc.expectedAddr == "" {
				assert.Nil(t, filter)
				return
			}
			assert.NotNil(t, filter)
			assert.Equal(t, tc.expectedScheme, filter.network)
			assert.Equal(t, tc.expectedAddr, filter.address)
		})
	}
}
