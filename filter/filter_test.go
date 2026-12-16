//go:build test
// +build test

package filter

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	api "github.com/Hsn723/ct-monitor/api/v1"
	"github.com/stretchr/testify/assert"
)

const (
	testFilterBin = "/tmp/ct-monitor/work/testfilter"

	luaDropDev = `function filter(is)
  local res = {}
  for _, i in ipairs(is) do
    local keep = true
    for _, d in ipairs(i.dns_names) do
      if d == "dev.example.org" then keep = false end
    end
    if keep then table.insert(res, i) end
  end
  return res
end`
	luaPassthrough = `function filter(is) return is end`
)

var (
	dummyIssuanceProd = api.Issuance{
		ID:           1,
		TBSSHA256:    "",
		Domains:      []string{"example.com", "www.example.com"},
		PubKeySHA256: "",
		Issuer:       api.Issuer{},
		NotBefore:    "",
		NotAfter:     "",
		CertSHA256:   "abc123",
	}
	dummyIssuanceDev = api.Issuance{
		ID:           2,
		TBSSHA256:    "",
		Domains:      []string{"dev.example.org"},
		PubKeySHA256: "",
		Issuer:       api.Issuer{},
		NotBefore:    "",
		NotAfter:     "",
		CertSHA256:   "def678",
	}
)

type dropIDTestCase struct {
	title     string
	dropIDs   []uint64
	inputIDs  []uint64
	expectIDs []uint64
}

type mockFilter struct {
	dropIDs []uint64
}

func (f mockFilter) Filter(issuances []api.Issuance) ([]api.Issuance, error) {
	res := []api.Issuance{}
	for _, i := range issuances {
		if slices.Contains(f.dropIDs, i.ID) {
			continue
		}
		res = append(res, i)
	}
	return res, nil
}

func TestApplyFilters(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	lua := func(name, content string) string {
		path := filepath.Join(dir, name+".lua")
		assert.NoError(t, os.WriteFile(path, []byte(content), 0644))
		return path
	}
	cases := []struct {
		title     string
		filters   []Config
		issuances []api.Issuance
		expected  []api.Issuance
		isErr     bool
	}{
		{
			title:     "Empty",
			filters:   []Config{{Path: testFilterBin}},
			issuances: []api.Issuance{},
			expected:  []api.Issuance{},
		},
		{
			title:   "Single",
			filters: []Config{{Path: testFilterBin}},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
		},
		{
			title:   "Multi",
			filters: []Config{{Path: testFilterBin}},
			issuances: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
		},
		{
			title:   "NonExisting",
			filters: []Config{{Path: "/dev/null"}},
			isErr:   true,
		},
		{
			title: "LuaPassthrough",
			filters: []Config{
				{Path: lua("passthrough", luaPassthrough)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
		},
		{
			title: "LuaEmpty",
			filters: []Config{
				{Path: lua("empty", luaPassthrough)},
			},
			issuances: []api.Issuance{},
			expected:  []api.Issuance{},
		},
		{
			title: "LuaDropDev",
			filters: []Config{
				{Path: lua("dropdev", luaDropDev)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
		},
		{
			title: "LuaNoFilterFunction",
			filters: []Config{
				{Path: lua("nofilter", `function notfilter(is) return is end`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
				dummyIssuanceDev,
			},
			isErr: true,
		},
		{
			title: "LuaSyntaxError",
			filters: []Config{
				{Path: lua("syntaxerror", `function filter(is`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title: "LuaRuntimeError",
			filters: []Config{
				{Path: lua("runtime", `function filter(is) error("boom") end`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title: "LuaReturnNonTable",
			filters: []Config{
				{Path: lua("nil", `function filter(is) return nil end`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title: "LuaSingleIssuanceInsteadOfList",
			filters: []Config{
				{Path: lua("single", `function filter(is) return is[1] end`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title: "LuaCycle",
			filters: []Config{
				{Path: lua("cycle", `function filter(is) local t = {} t[1] = t return t end`)},
			},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title:   "LuaNonExisting",
			filters: []Config{{Path: "/nonexistent/filter.lua"}},
			issuances: []api.Issuance{
				dummyIssuanceProd,
			},
			expected: []api.Issuance{
				dummyIssuanceProd,
			},
			isErr: true,
		},
		{
			title: "MixFilters",
			filters: []Config{
				{Path: testFilterBin},
				{Path: lua("mixrpclua", luaDropDev)},
			},
			issuances: []api.Issuance{
				dummyIssuanceDev,
				dummyIssuanceProd,
			},
			expected: []api.Issuance{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			actual, err := ApplyFilters(tc.filters, tc.issuances)
			if tc.isErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.ElementsMatch(t, tc.expected, actual)
		})
	}
}

func TestGetFilter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title  string
		filter string
		expect IssuanceFilter
	}{
		{
			title:  "LuaFilter",
			filter: "filter.lua",
			expect: &LuaIssuanceFilter{},
		},
		{
			title:  "RemoteRPCFilter",
			filter: "tcp://localhost:1234",
			expect: &RemoteRPCIssuanceFilter{},
		},
		{
			title:  "LocalRPCFilter",
			filter: "/path/to/local/filter",
			expect: &LocalRPCIssuanceFilter{},
		},
		{
			title:  "GRPCFilter",
			filter: "grpc://localhost:50051",
			expect: &GRPCIssuanceFilter{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			fc := Config{Path: tc.filter}
			actual := getFilter(fc)
			assert.IsType(t, tc.expect, actual)
		})
	}
}

func TestBuildFilterList(t *testing.T) {
	t.Parallel()
	cases := []struct {
		title  string
		global []Config
		domain []Config
		expect []Config
	}{
		{
			title:  "NoFilters",
			expect: []Config{},
		},
		{
			title:  "GlobalFiltersOnly",
			global: []Config{{Path: "global1", Stage: PostStage}, {Path: "global2"}},
			expect: []Config{{Path: "global2"}, {Path: "global1", Stage: PostStage}},
		},
		{
			title:  "DomainFiltersOnly",
			domain: []Config{{Path: "domain1", Stage: PostStage}, {Path: "domain2"}},
			expect: []Config{{Path: "domain1", Stage: PostStage}, {Path: "domain2"}},
		},
		{
			title:  "GlobalAndDomainFilters",
			global: []Config{{Path: "global1", Stage: PostStage}, {Path: "global2"}},
			domain: []Config{{Path: "domain1", Stage: PostStage}, {Path: "domain2"}},
			expect: []Config{{Path: "global2"}, {Path: "domain1", Stage: PostStage}, {Path: "domain2"}, {Path: "global1", Stage: PostStage}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()
			actual := BuildFilterList(tc.global, tc.domain)
			assert.Equal(t, tc.expect, actual)
		})
	}
}
