package collector

import (
	"log/slog"
	"time"

	"github.com/onedr0p/exportarr/internal/arr/client"
	"github.com/onedr0p/exportarr/internal/arr/config"
	"github.com/onedr0p/exportarr/internal/arr/model"
	"github.com/prometheus/client_golang/prometheus"
)

type commandCollector struct {
	client       *client.Client
	config       *config.ArrConfig // App configuration
	countMetric  *prometheus.Desc  // Commands by name and status
	oldestMetric *prometheus.Desc  // Oldest queued/started command by name
	errorMetric  *prometheus.Desc  // Error Description for use with InvalidMetric
}

// NewCommandCollector builds a collector for the command endpoint: what the
// command queue holds and how long the oldest waiting or running command has
// been there, so a starved queue (e.g. a deep search backlog holding back
// RefreshMonitoredDownloads) is visible.
func NewCommandCollector(httpClient *client.Client, c *config.ArrConfig) prometheus.Collector {
	return &commandCollector{
		client:       httpClient,
		config:       c,
		countMetric:  newDesc(c.App, "commands", "Number of commands in the command list by name and status (finished commands stay listed only briefly)", []string{"name", "status"}, c.URL),
		oldestMetric: newDesc(c.App, "command_oldest_timestamp_seconds", "Unix time the oldest queued command was queued, or the oldest started command started, by name and status", []string{"name", "status"}, c.URL),
		errorMetric:  newDesc(c.App, "command_collector_error", "Error while collecting metrics", nil, c.URL),
	}
}

func (collector *commandCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- collector.errorMetric
	ch <- collector.countMetric
	ch <- collector.oldestMetric
}

func (collector *commandCollector) Collect(ch chan<- prometheus.Metric) {
	log := slog.With("collector", "command")
	defer recoverCollect(log, ch, collector.errorMetric)
	commands, err := client.Get[model.Commands](collector.client, "command")
	if err != nil {
		emitError(log, ch, collector.errorMetric, "Error getting commands", "error", err)
		return
	}
	counts := map[[2]string]int{}
	oldest := map[[2]string]time.Time{}
	for _, c := range commands {
		key := [2]string{c.Name, c.Status}
		counts[key]++
		var since time.Time
		switch c.Status {
		case "queued":
			since = c.Queued
		case "started":
			since = c.Started
		default:
			continue
		}
		if since.Year() <= 1 {
			continue
		}
		if cur, ok := oldest[key]; !ok || since.Before(cur) {
			oldest[key] = since
		}
	}
	// Always export the queued/started totals' zero so "empty queue" differs
	// from "scrape failed" (as the queue collector does, #389).
	for _, status := range []string{"queued", "started"} {
		if _, ok := counts[[2]string{"", status}]; !ok {
			counts[[2]string{"", status}] = 0
		}
	}
	for key, n := range counts {
		ch <- prometheus.MustNewConstMetric(collector.countMetric, prometheus.GaugeValue, float64(n), key[0], key[1])
	}
	for key, t := range oldest {
		emitTimestamp(ch, collector.oldestMetric, t, key[0], key[1])
	}
}
