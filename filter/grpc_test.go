//go:build test
// +build test

package filter

import (
	"context"
	"net"
	"testing"

	api "github.com/Hsn723/ct-monitor/api/v1"
	pb "github.com/Hsn723/ct-monitor/api/v1/filterpb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type mockGRPCServer struct {
	pb.UnimplementedIssuanceFilterServer
	dropIDs []uint64
}

func (s mockGRPCServer) Filter(_ context.Context, req *pb.FilterRequest) (*pb.FilterResponse, error) {
	res, err := mockFilter{dropIDs: s.dropIDs}.Filter(api.IssuancesFromProto(req.GetIssuances()))
	if err != nil {
		return nil, err
	}
	return &pb.FilterResponse{Issuances: api.IssuancesToProto(res)}, nil
}

func TestGRPCIssuanceFilter(t *testing.T) {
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

			srv := grpc.NewServer()
			pb.RegisterIssuanceFilterServer(srv, mockGRPCServer{dropIDs: tc.dropIDs})
			go func() {
				_ = srv.Serve(ln)
			}()
			defer srv.Stop()

			fc := Config{Path: "grpc://" + ln.Addr().String()}
			filter := NewGRPCIssuanceFilter(fc)
			require.NotNil(t, filter)

			actual, err := filter.Filter(func() []api.Issuance {
				input := []api.Issuance{}
				for _, id := range tc.inputIDs {
					issuance := api.Issuance{}
					issuance.ID = id
					input = append(input, issuance)
				}
				return input
			}())
			assert.NoError(t, err)

			actualIDs := []uint64{}
			for _, i := range actual {
				actualIDs = append(actualIDs, i.ID)
			}
			assert.Equal(t, tc.expectIDs, actualIDs)
		})
	}
}

func TestIsGRPCFilter(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		address  string
		expected bool
	}{
		{
			name:     "ValidGRPCAddress",
			address:  "grpc://localhost:50051",
			expected: true,
		},
		{
			name:     "ValidGRPCSAddress",
			address:  "grpcs://localhost:50051",
			expected: true,
		},
		{
			name:     "InvalidScheme",
			address:  "http://localhost:50051",
			expected: false,
		},
		{
			name:    "InvalidAddress",
			address: "\x00",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			actual := isGRPCFilter(tc.address)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNewGRPCIssuanceFilter(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		address        string
		expectedScheme string
		expectedAddr   string
	}{
		{
			name:           "ValidGRPCAddress",
			address:        "grpc://localhost:50051",
			expectedScheme: "grpc",
			expectedAddr:   "localhost:50051",
		},
		{
			name:           "ValidGRPCSAddress",
			address:        "grpcs://localhost:50051",
			expectedScheme: "grpcs",
			expectedAddr:   "localhost:50051",
		},
		{
			name:    "InvalidScheme",
			address: "http://localhost:50051",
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
			filter := NewGRPCIssuanceFilter(fc)
			if tc.expectedScheme == "" && tc.expectedAddr == "" {
				assert.Nil(t, filter)
			} else {
				require.NotNil(t, filter)
				assert.Equal(t, tc.expectedScheme, filter.scheme)
				assert.Equal(t, tc.expectedAddr, filter.target)
			}
		})
	}
}
