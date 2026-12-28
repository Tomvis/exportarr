package collector

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/onedr0p/exportarr/internal/assert"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	client "github.com/onedr0p/exportarr/internal/arr/client"
	"github.com/onedr0p/exportarr/internal/arr/config"
	"github.com/onedr0p/exportarr/internal/fixtures"
)

// sharedArrApps are the apps that serve the system/task and command endpoints.
var sharedArrApps = []struct {
	app        string
	apiVersion string
}{
	{"radarr", "v3"},
	{"sonarr", "v3"},
	{"lidarr", "v1"},
	{"prowlarr", "v1"},
}

// runSharedCollectorTest checks one shared collector against a common
// expected-metrics fixture for every app in sharedArrApps.
func runSharedCollectorTest(t *testing.T, endpoint, expectedFile string, build func(*client.Client, *config.ArrConfig) prometheus.Collector) {
	for _, tt := range sharedArrApps {
		t.Run(tt.app, func(t *testing.T) {
			path := "/api/" + tt.apiVersion + "/" + endpoint
			ts, err := fixtures.NewTestSharedServer(t, func(_ http.ResponseWriter, r *http.Request) {
				assert.Contains(t, r.URL.Path, path)
			})
			assert.NoError(t, err)
			defer ts.Close()

			c := &config.ArrConfig{App: tt.app, APIVersion: tt.apiVersion, URL: ts.URL, APIKey: fixtures.APIKey}
			cl, err := client.NewClient(c)
			assert.NoError(t, err)

			b, err := os.ReadFile(fixtures.CommonFixturesPath + expectedFile) //nolint:gosec // test fixture path
			assert.NoError(t, err)
			expected := strings.ReplaceAll(string(b), "SOMEURL", ts.URL)
			expected = strings.ReplaceAll(expected, "APP", tt.app)

			assert.NotPanics(t, func() {
				err = testutil.CollectAndCompare(build(cl, c), strings.NewReader(expected))
			})
			assert.NoError(t, err)
		})
	}
}

// runFailureTest checks a collector reports an error (and does not panic)
// when the endpoint fails.
func runFailureTest(t *testing.T, build func(*client.Client, *config.ArrConfig) prometheus.Collector) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	c := &config.ArrConfig{URL: ts.URL, APIKey: fixtures.APIKey}
	cl, err := client.NewClient(c)
	assert.NoError(t, err)

	assert.NotPanics(t, func() {
		err := testutil.CollectAndCompare(build(cl, c), strings.NewReader(""))
		assert.Error(t, err)
	}, "Collecting metrics should not panic on failure")
}

func TestSystemTaskCollect(t *testing.T) {
	runSharedCollectorTest(t, "system/task", "expected_task_metrics.txt", NewSystemTaskCollector)
}

func TestSystemTaskCollect_FailureDoesntPanic(t *testing.T) {
	runFailureTest(t, NewSystemTaskCollector)
}

func TestParseTimeSpan(t *testing.T) {
	var tests = []struct {
		in   string
		want time.Duration
	}{
		{"00:00:00", 0},
		{"00:00:00.4138860", 413886 * time.Microsecond},
		{"00:03:28.0863027", 3*time.Minute + 28*time.Second + 86302700*time.Nanosecond},
		{"1.02:00:00", 26 * time.Hour},
		{"-00:00:01", -time.Second},
	}
	for _, tt := range tests {
		got, err := parseTimeSpan(tt.in)
		assert.NoError(t, err)
		assert.True(t, (got-tt.want).Abs() < time.Microsecond, tt.in, got)
	}
	for _, bad := range []string{"", "12", "aa:00:00", "x.00:00:00", "00:00:zz"} {
		_, err := parseTimeSpan(bad)
		assert.Error(t, err, bad)
	}
}
