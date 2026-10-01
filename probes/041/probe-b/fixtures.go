package probeb

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

type FixtureMeasurements struct {
	Cases     int
	Errors    int
	ErrorRate float64
}

func GenerateStandIns(wadPath, outputDir string) (FixtureMeasurements, error) {
	wad, err := OpenWAD(wadPath)
	if err != nil {
		return FixtureMeasurements{}, err
	}
	patchNames := []string{"STBAR", "STTPRCNT", "TITLEPIC", "WIMAP0", "M_DOOM", "M_NGAME"}
	for digit := 0; digit < 10; digit++ {
		patchNames = append(patchNames, fmt.Sprintf("STTNUM%d", digit))
	}
	for key := 0; key < 6; key++ {
		patchNames = append(patchNames, fmt.Sprintf("STKEYS%d", key))
	}
	patches, err := wad.requiredPatches(patchNames...)
	if err != nil {
		return FixtureMeasurements{}, err
	}
	matcher, err := NewMatcher(wad)
	if err != nil {
		return FixtureMeasurements{}, err
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return FixtureMeasurements{}, err
	}

	measurements := FixtureMeasurements{}
	results := []string{"fixture_source=WAD-composed stand-ins (not real game captures)"}
	check := func(name string, frame *image.RGBA, predicate func(Result) bool) error {
		got := matcher.Recognize(frame)
		measurements.Cases++
		outcome := "PASS"
		if !predicate(got) {
			measurements.Errors++
			outcome = "FAIL"
		}
		results = append(results, fmt.Sprintf("standin_%s.png\t%s\tstatus_bar=%t\thealth=%d\tammo=%d\tkeys=%v\treason=%s",
			name, outcome, got.HasStatusBar, got.Health, got.Ammo, got.Keys, got.Reason))
		file, err := os.Create(filepath.Join(outputDir, "standin_"+name+".png"))
		if err != nil {
			return err
		}
		if err := png.Encode(file, frame); err != nil {
			file.Close()
			return err
		}
		return file.Close()
	}
	status := func(result Result) bool { return result.HasStatusBar }

	for _, health := range []int{0, 7, 42, 100, 200} {
		frame := wad.composeStatusbar(patches, health, 50, [3]bool{})
		if err := check(fmt.Sprintf("health_%d", health), frame,
			func(result Result) bool { return status(result) && result.Health == health }); err != nil {
			return FixtureMeasurements{}, err
		}
	}
	for _, ammo := range []int{0, 123} {
		frame := wad.composeStatusbar(patches, 100, ammo, [3]bool{})
		if err := check(fmt.Sprintf("ammo_%d", ammo), frame,
			func(result Result) bool { return status(result) && result.Ammo == ammo }); err != nil {
			return FixtureMeasurements{}, err
		}
	}
	for slot := 0; slot < 3; slot++ {
		frame := wad.composeStatusbar(patches, 100, 50, [3]bool{})
		if err := check(fmt.Sprintf("keyslot_%d_empty", slot), frame,
			func(result Result) bool { return status(result) && !result.Keys[slot] }); err != nil {
			return FixtureMeasurements{}, err
		}
		for _, key := range []int{slot, slot + 3} {
			frame := wad.composeStatusbar(patches, 100, 50, [3]bool{})
			drawPatch(frame, patches[fmt.Sprintf("STKEYS%d", key)], 239, 171+slot*10)
			if err := check(fmt.Sprintf("keyslot_%d_present_%d", slot, key), frame,
				func(result Result) bool { return status(result) && result.Keys[slot] }); err != nil {
				return FixtureMeasurements{}, err
			}
		}
	}

	menu := wad.composeStatusbar(patches, 100, 50, [3]bool{})
	drawPatch(menu, patches["M_DOOM"], 94, 2)
	drawPatch(menu, patches["M_NGAME"], 96, 64)
	if err := check("negative_menu_over_game", menu, func(result Result) bool { return !result.HasStatusBar }); err != nil {
		return FixtureMeasurements{}, err
	}
	intermission := image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight))
	drawPatch(intermission, patches["WIMAP0"], 0, 0)
	if err := check("negative_intermission", intermission, func(result Result) bool { return !result.HasStatusBar }); err != nil {
		return FixtureMeasurements{}, err
	}
	title := image.NewRGBA(image.Rect(0, 0, frameWidth, frameHeight))
	drawPatch(title, patches["TITLEPIC"], 0, 0)
	if err := check("negative_title", title, func(result Result) bool { return !result.HasStatusBar }); err != nil {
		return FixtureMeasurements{}, err
	}
	measurements.ErrorRate = float64(measurements.Errors) / float64(measurements.Cases)
	manifest := filepath.Join(outputDir, "RESULTS.txt")
	results = append(results, fmt.Sprintf("cases=%d", measurements.Cases),
		fmt.Sprintf("errors=%d", measurements.Errors), fmt.Sprintf("error_rate=%.6f", measurements.ErrorRate))
	contents := strings.Join(results, "\n") + "\n"
	if err := os.WriteFile(manifest, []byte(contents), 0644); err != nil {
		return FixtureMeasurements{}, err
	}
	return measurements, nil
}
