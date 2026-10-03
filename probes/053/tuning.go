package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

type tuneConfig struct {
	paintMode   int
	background  int
	clearEach   bool
	animation   int
	alternate   bool
	incremental bool
}

type tuneConstraints struct {
	paint       bool
	background  bool
	clear       bool
	incremental bool
}

type tuneResult struct {
	config     tuneConfig
	frames     uint64
	compose1s  time.Duration
	write1s    time.Duration
	composeAvg time.Duration
	writeAvg   time.Duration
	writeMax   time.Duration
	lastBytes  int
	valid      bool
}

func runTune(app *demo, duration time.Duration, forceAlt bool, constraints tuneConstraints, keys <-chan int, resizes <-chan os.Signal, interrupts <-chan os.Signal, restoreRaw func(), outPath string) error {
	base := tuneConfig{
		paintMode: app.paintMode, background: app.background, clearEach: app.clearEach,
		animation: app.animation, alternate: app.alternate, incremental: app.incremental,
	}
	configs := tuneConfigs(base, forceAlt, constraints)
	results := make([]tuneResult, 0, len(configs))
	interval := time.Second / time.Duration(app.fps)
	var runErr error
	interrupted := false
	for _, config := range configs {
		app.applyTuneConfig(config)
		ticker := time.NewTicker(interval)
		timer := time.NewTimer(duration)
		active := true
		for active {
			select {
			case <-ticker.C:
				if err := app.paint(); err != nil {
					runErr = err
					active = false
					interrupted = true
				}
			case <-timer.C:
				active = false
			case <-resizes:
				if err := app.resize(); err != nil {
					runErr = err
					active = false
					interrupted = true
				}
			case <-interrupts:
				active = false
				interrupted = true
			case key := <-keys:
				if key == 'q' || key == 'Q' || key == 3 || key == keyF10 {
					active = false
					interrupted = true
				}
			}
		}
		ticker.Stop()
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		results = append(results, app.tuneResult(config, time.Now()))
		if interrupted {
			break
		}
	}
	if app.alternate {
		app.setAlternate(false)
	}
	restoreRaw()
	_, _ = fmt.Fprint(os.Stdout, "\x1b[0m\x1b[?25h\r\n")
	summary := formatTuneSummary(results, duration, interrupted)
	_, _ = fmt.Fprint(os.Stdout, summary)
	if outPath != "" {
		if err := os.WriteFile(outPath, []byte(summary), 0o644); err != nil {
			return fmt.Errorf("write tune results to %q: %w", outPath, err)
		}
	}
	return runErr
}

func tuneConfigs(base tuneConfig, forceAlt bool, constraints tuneConstraints) []tuneConfig {
	configs := []tuneConfig{base}
	if !constraints.paint {
		for mode := 0; mode < paintModeCount; mode++ {
			if mode == base.paintMode {
				continue
			}
			candidate := base
			candidate.paintMode = mode
			configs = append(configs, candidate)
		}
	}
	if !constraints.background {
		for mode := 0; mode < backgroundModeCount; mode++ {
			if mode == base.background {
				continue
			}
			candidate := base
			candidate.background = mode
			configs = append(configs, candidate)
		}
	}
	if !constraints.clear {
		for _, clear := range []bool{false, true} {
			if clear == base.clearEach {
				continue
			}
			candidate := base
			candidate.clearEach = clear
			configs = append(configs, candidate)
		}
	}
	if !constraints.incremental {
		candidate := base
		candidate.incremental = !base.incremental
		configs = append(configs, candidate)
	}
	if !forceAlt {
		candidate := base
		candidate.alternate = !base.alternate
		configs = append(configs, candidate)
	}
	return configs
}

func (d *demo) applyTuneConfig(config tuneConfig) {
	d.paintMode = config.paintMode
	d.background = config.background
	d.clearEach = config.clearEach
	d.animation = config.animation
	d.incremental = config.incremental
	d.setAlternate(config.alternate)
	d.resetMetrics()
}

func (d *demo) tuneResult(config tuneConfig, now time.Time) tuneResult {
	compose1s, write1s := d.movingAverage(now)
	result := tuneResult{
		config: config, frames: d.frames, compose1s: compose1s, write1s: write1s,
		writeMax: d.maxWrite, lastBytes: d.lastBytes, valid: d.frames > 0,
	}
	if d.frames > 0 {
		result.composeAvg = d.totalBuild / time.Duration(d.frames)
		result.writeAvg = d.totalWrite / time.Duration(d.frames)
	}
	return result
}

func formatTuneSummary(results []tuneResult, duration time.Duration, interrupted bool) string {
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].valid != results[j].valid {
			return results[i].valid
		}
		return results[i].compose1s+results[i].write1s < results[j].compose1s+results[j].write1s
	})
	var summary strings.Builder
	fmt.Fprintf(&summary, "Ranked tune results (1s compose + write average; %s per configuration):\n", duration)
	for index, result := range results {
		if !result.valid {
			fmt.Fprintf(&summary, "%2d. %s | no frames recorded\n", index+1, result.config.String())
			continue
		}
		fmt.Fprintf(&summary, "%2d. %s | compose %s (avg %s)  write %s (avg %s, max %s)  frames %d  bytes %s\n",
			index+1, result.config.String(), formatMillis(result.compose1s), formatMillis(result.composeAvg),
			formatMillis(result.write1s), formatMillis(result.writeAvg), formatMillis(result.writeMax),
			result.frames, formatBytes(result.lastBytes))
	}
	if interrupted {
		fmt.Fprintln(&summary, "Tune stopped early.")
	}
	return summary.String()
}

func (config tuneConfig) String() string {
	clear := 0
	if config.clearEach {
		clear = 1
	}
	alt := 0
	if config.alternate {
		alt = 1
	}
	return fmt.Sprintf("paint=%s background=%s clear=%d anim=%s altscreen=%d incremental=%t",
		paintModeName(config.paintMode), backgroundModeName(config.background), clear,
		animationName(config.animation), alt, config.incremental)
}
