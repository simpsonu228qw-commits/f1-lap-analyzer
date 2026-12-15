package main

import (
"encoding/json"
"flag"
"fmt"
"io"
"os"
"strings"

"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
)

type exportedLap struct {
Driver       string `json:"driver"`
Index        int    `json:"index"`
Milliseconds int64  `json:"milliseconds"`
Formatted    string `json:"formatted"`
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

src, err := dataset.ReadFile(inputPath)
if err != nil {
return fail(stderr, 1, err.Error())
}
driver := strings.TrimSpace(src.Driver)
if err := dataset.ValidateDriver(driver); err != nil {
return fail(stderr, 1, err.Error())
}
if len(src.Values) == 0 {
return fail(stderr, 1, "у вхідному файлі немає кіл (values)")
}

out := make([]exportedLap, 0, len(src.Values))
for i, rawMS := range src.Values {
ms := int64(rawMS)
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

func formatLapMS(ms int64) string {
minutes := ms / 60000
seconds := (ms % 60000) / 1000
millis := ms % 1000
return fmt.Sprintf("%d:%02d.%03d", minutes, seconds, millis)
}

func printExportLapsHelp(out io.Writer) {
fmt.Fprintln(out, "export-laps --input dataset.json --output laps.json")
fmt.Fprintln(out, "  --input   шлях вхідного JSON-файлу з колами")
fmt.Fprintln(out, "  --output  шлях вихідного JSON-файлу (driver, index, milliseconds, formatted)")
}