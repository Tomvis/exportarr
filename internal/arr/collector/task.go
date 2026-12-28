package collector

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/onedr0p/exportarr/internal/arr/client"
	"github.com/onedr0p/exportarr/internal/arr/config"
	"github.com/onedr0p/exportarr/internal/arr/model"
	"github.com/prometheus/client_golang/prometheus"
)

type systemTaskCollector struct {
	client              *client.Client
	config              *config.ArrConfig // App configuration
	lastExecutionMetric *prometheus.Desc  // Unix time each task last finished
	lastStartMetric     *prometheus.Desc  // Unix time each task last started
	nextExecutionMetric *prometheus.Desc  // Unix time each task is next due
	lastDurationMetric  *prometheus.Desc  // Duration of each task's last run
	intervalMetric      *prometheus.Desc  // Configured interval of each task
	errorMetric         *prometheus.Desc  // Error Description for use with InvalidMetric
}

// NewSystemTaskCollector builds a collector for the system/task endpoint: the
// scheduler state of every task, so a stalled scheduler (a task long past its
// interval) is visible.
func NewSystemTaskCollector(httpClient *client.Client, c *config.ArrConfig) prometheus.Collector {
	labels := []string{"task"}
	return &systemTaskCollector{
		client:              httpClient,
		config:              c,
		lastExecutionMetric: newDesc(c.App, "task_last_execution_timestamp_seconds", "Unix time the scheduled task last finished", labels, c.URL),
		lastStartMetric:     newDesc(c.App, "task_last_start_timestamp_seconds", "Unix time the scheduled task last started", labels, c.URL),
		nextExecutionMetric: newDesc(c.App, "task_next_execution_timestamp_seconds", "Unix time the scheduled task is next due (absent for disabled tasks)", labels, c.URL),
		lastDurationMetric:  newDesc(c.App, "task_last_duration_seconds", "Duration of the scheduled task's last run", labels, c.URL),
		intervalMetric:      newDesc(c.App, "task_interval_seconds", "Configured interval of the scheduled task (0 = disabled)", labels, c.URL),
		errorMetric:         newDesc(c.App, "task_collector_error", "Error while collecting metrics", nil, c.URL),
	}
}

func (collector *systemTaskCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- collector.errorMetric
	ch <- collector.lastExecutionMetric
	ch <- collector.lastStartMetric
	ch <- collector.nextExecutionMetric
	ch <- collector.lastDurationMetric
	ch <- collector.intervalMetric
}

func (collector *systemTaskCollector) Collect(ch chan<- prometheus.Metric) {
	log := slog.With("collector", "systemTask")
	defer recoverCollect(log, ch, collector.errorMetric)
	tasks, err := client.Get[model.SystemTasks](collector.client, "system/task")
	if err != nil {
		emitError(log, ch, collector.errorMetric, "Error getting system tasks", "error", err)
		return
	}
	for _, t := range tasks {
		ch <- prometheus.MustNewConstMetric(collector.intervalMetric, prometheus.GaugeValue, float64(t.Interval*60), t.TaskName)
		// A task that never ran reports 0001-01-01; leave its timestamps out
		// rather than exporting year 1.
		emitTimestamp(ch, collector.lastExecutionMetric, t.LastExecution, t.TaskName)
		emitTimestamp(ch, collector.lastStartMetric, t.LastStartTime, t.TaskName)
		// The apps report a disabled task as due at its last run, which would
		// look overdue forever.
		if t.Interval > 0 {
			emitTimestamp(ch, collector.nextExecutionMetric, t.NextExecution, t.TaskName)
		}
		// The apps compute the duration as last run minus last start, so it is
		// meaningless until a start has been recorded.
		if t.LastDuration != "" && !isUnsetTime(t.LastStartTime) {
			d, err := parseTimeSpan(t.LastDuration)
			if err != nil {
				log.Warn("Unparseable task duration", "task", t.TaskName, "duration", t.LastDuration, "error", err)
				continue
			}
			ch <- prometheus.MustNewConstMetric(collector.lastDurationMetric, prometheus.GaugeValue, d.Seconds(), t.TaskName)
		}
	}
}

// isUnsetTime reports whether t is the year-1 value the apps use for "never".
func isUnsetTime(t time.Time) bool {
	return t.Year() <= 1
}

// emitTimestamp emits t as Unix seconds, skipping unset times.
func emitTimestamp(ch chan<- prometheus.Metric, desc *prometheus.Desc, t time.Time, labels ...string) {
	if isUnsetTime(t) {
		return
	}
	ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, float64(t.Unix())+float64(t.Nanosecond())/1e9, labels...)
}

// parseTimeSpan parses a .NET TimeSpan string: "[-][d.]hh:mm:ss[.fffffff]".
func parseTimeSpan(s string) (time.Duration, error) {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var days int64
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("want hh:mm:ss, got %q", s)
	}
	if d, h, ok := strings.Cut(parts[0], "."); ok {
		n, err := strconv.ParseInt(d, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("days in %q: %w", s, err)
		}
		days, parts[0] = n, h
	}
	h, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("hours in %q: %w", s, err)
	}
	m, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("minutes in %q: %w", s, err)
	}
	sec, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return 0, fmt.Errorf("seconds in %q: %w", s, err)
	}
	d := time.Duration(days)*24*time.Hour + time.Duration(h)*time.Hour + time.Duration(m)*time.Minute +
		time.Duration(sec*float64(time.Second))
	if neg {
		d = -d
	}
	return d, nil
}
