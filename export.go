package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type exportedLap struct {
	Driver       string `json:"driver"`
	Index        int    `json:"index"`
	Milliseconds int    `json:"milliseconds"`
	Formatted    string `json:"formatted"`
}

// Підтримує стандартний формат dataset.json проєкту (subject/driver + laps).
type inputLapsFile struct {
	Subject string `json:"subject"`
	Driver  string `json:"driver"`
	Values  []int  `json:"values"`
}

func runExportLaps(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-laps", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var inputPath string
	var outputPath string
	fs.StringVar(&inputPath, "input", "", "шлях вхідного JSON-файлу")
	fs.StringVar(&outputPath, "output", "", "шлях вихідного JSON-файлу")

	if err := fs.Parse(args); err != nil {
		return fail(stderr, 2, err.Error())
	}
	if fs.NArg() > 0 {
		return fail(stderr, 2, "команда export-laps не приймає зайвих аргументів")
	}
	if strings.TrimSpace(inputPath) == "" || strings.TrimSpace(outputPath) == "" {
		return fail(stderr, 2, "потрібні прапорці --input і --output")
	}

	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fail(stderr, 1, fmt.Sprintf("читання %q: %v", inputPath, err))
	}

	var src inputLapsFile
	if err := json.Unmarshal(raw, &src); err != nil {
		return fail(stderr, 1, fmt.Sprintf("розбір JSON %q: %v", inputPath, err))
	}
	if len(src.Values) == 0 {
		return fail(stderr, 1, "у вхідному файлі немає кіл (laps)")
	}

	driver := strings.TrimSpace(src.Driver)
	if driver == "" {
		driver = strings.TrimSpace(src.Subject)
	}
	if driver == "" {
		return fail(stderr, 1, "у вхідному файлі не вказано пілота (driver/subject)")
	}

	out := make([]exportedLap, 0, len(src.Values))
	for i, ms := range src.Values {
		if ms < 0 {
			return fail(stderr, 1, fmt.Sprintf("некоректний час кола #%d: %d мс", i+1, ms))
		}
		out = append(out, exportedLap{
			Driver:       driver,
			Index:        i + 1,
			Milliseconds: ms,
			Formatted:    formatLapMS(ms),
		})
	}

	encoded, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fail(stderr, 1, fmt.Sprintf("формування JSON: %v", err))
	}
	encoded = append(encoded, '\n')

	if err := os.WriteFile(outputPath, encoded, 0o644); err != nil {
		return fail(stderr, 1, fmt.Sprintf("запис %q: %v", outputPath, err))
	}

	fmt.Fprintf(stdout, "Експортовано кіл: %d -> %s\n", len(out), outputPath)
	return 0
}

// formatLapMS форматує цілі мілісекунди у вигляд m:ss.mmm без округлення.
func formatLapMS(ms int) string {
	minutes := ms / 60000
	seconds := (ms % 60000) / 1000
	millis := ms % 1000
	return fmt.Sprintf("%d:%02d.%03d", minutes, seconds, millis)
}

func printExportLapsHelp(out io.Writer) {
	fmt.Fprintln(out, `export-laps --input dataset.json --output laps.json
  --input   шлях вхідного JSON-файлу з колами
  --output  шлях вихідного JSON-файлу (driver, index, milliseconds, formatted)`)
}

var _ = errors.New
