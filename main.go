package main

import (
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	playlistURL  = "https://music.youtube.com/playlist?list=LM"
	outputDir    = "./downloads"
	archiveFile  = "./downloads/archive.txt"
	cookiesFile  = "./cookies.txt"
	pollInterval = time.Hour
	audioFormat  = "mp3"
	metricsPort  = ":2112"
)

// Prometheus metrics
var (
	runSuccess = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "ytmusic_run_success_total",
		Help: "Total number of successful yt-dlp runs.",
	})
	runFailure = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "ytmusic_run_failure_total",
		Help: "Total number of failed yt-dlp runs.",
	})
	lastRunDuration = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "ytmusic_last_run_duration_seconds",
		Help: "Duration in seconds of the last yt-dlp run.",
	})
)

func init() {
	prometheus.MustRegister(runSuccess, runFailure, lastRunDuration)
}

func runYTDLP() error {
	start := time.Now()

	err := os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return err
	}

	cmd := exec.Command("yt-dlp",
		"--cookies", cookiesFile,
		"--format", "bestaudio",
		"--extract-audio",
		"--embed-metadata",
		"--embed-thumbnail",
		"--add-metadata",q 
		"--metadata-from-title", "%(artist)s - %(title)s",
		"--audio-format", audioFormat,
		"--output", filepath.Join(outputDir, "%(artist)s - %(title)s.%(ext)s"),
		"--download-archive", archiveFile,
		playlistURL,
		"-v",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Println("[ytmusic-monitor] Running yt-dlp...")

	err = cmd.Run()
	duration := time.Since(start).Seconds()
	lastRunDuration.Set(duration)

	if err != nil {
		runFailure.Inc()
		log.Printf("[ytmusic-monitor] yt-dlp failed: %v\n", err)
		return err
	}

	runSuccess.Inc()
	log.Printf("[ytmusic-monitor] yt-dlp finished in %.2f seconds\n", duration)
	return nil
}

func startMetricsServer() {
	http.Handle("/metrics", promhttp.Handler())
	log.Printf("[ytmusic-monitor] Starting metrics server on %s\n", metricsPort)
	log.Fatal(http.ListenAndServe(metricsPort, nil))
}

func main() {
	go startMetricsServer()

	for {
		runYTDLP()
		log.Printf("[ytmusic-monitor] Sleeping for %v...\n", pollInterval)
		time.Sleep(pollInterval)
	}
}
