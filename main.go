package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/report"
)

const appName = "f1-lap-analyzer"
const appVersion = "0.4.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	// Підтримуємо go run . -- analyze і запуск готового файла без --.
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return fail(stderr, 2, "вкажіть команду analyze, export-laps, help або version")
	}

	switch args[0] {
	case "help":
		if len(args) != 1 {
			return fail(stderr, 2, "команда help не приймає додаткових аргументів")
		}
		fmt.Fprintln(stdout, appName, "— варіант 17, час кола у Формулі-1")
		fmt.Fprintln(stdout, "Команди: analyze, export-laps, help, version")
		printAnalyzeHelp(stdout)
		printExportLapsHelp(stdout)
	case "version":
		if len(args) != 1 {
			return fail(stderr, 2, "команда version не приймає додаткових аргументів")
		}
		fmt.Fprintln(stdout, appName, appVersion)
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "export-laps":
		return runExportLaps(args[1:], stdout, stderr)
	default:
		return fail(stderr, 2, fmt.Sprintf("невідома команда %q", args[0]))
	}
	return 0
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args)
	if err == flag.ErrHelp {
		printAnalyzeHelp(stdout)
		return 0
	}
	if err != nil {
		return fail(stderr, 2, err.Error())
	}

	data, err := getData(opts, generateData)
	if err != nil {
		return fail(stderr, 1, err.Error())
	}
	// Обидва режими використовують одну перевірку і той самий аналіз.
	series, err := data.Series()
	if err != nil {
		if opts.Mode == "offline" {
			return fail(stderr, 1, fmt.Sprintf("дані з %q: %v", opts.Input, err))
		}
		return fail(stderr, 1, err.Error())
	}
	result, err := series.Analyze()
	if err != nil {
		return fail(stderr, 1, err.Error())
	}
	if err := saveResults(opts, data, result); err != nil {
		return fail(stderr, 1, err.Error())
	}
	printReport(stdout, result, !opts.NoColor)
	return 0
}

// У тесті замість генератора передаємо функцію, що рахує виклики.
func getData(opts options, generate func(options) (dataset.Dataset, error)) (dataset.Dataset, error) {
	if opts.Mode == "offline" {
		return dataset.ReadFile(opts.Input)
	}
	return generate(opts)
}

func generateData(opts options) (dataset.Dataset, error) {
	var values []int
	var err error
	if opts.Seed != nil {
		values, err = f1laps.GenerateWithSeed(opts.Count, opts.Driver, *opts.Seed)
	} else {
		values, err = f1laps.Generate(opts.Count, opts.Driver)
	}
	if err != nil {
		return dataset.Dataset{}, fmt.Errorf("помилка генератора: %w", err)
	}
	if len(values) != opts.Count {
		return dataset.Dataset{}, fmt.Errorf("генератор повернув неправильну кількість кіл")
	}
	return dataset.Dataset{
		SchemaVersion: dataset.SchemaVersion,
		Variant:       dataset.Variant,
		Driver:        opts.Driver,
		Unit:          "ms",
		Source:        "generator",
		ObtainedAt:    time.Now().UTC().Format(time.RFC3339),
		Seed:          opts.Seed,
		Values:        values,
	}, nil
}

func saveResults(opts options, data dataset.Dataset, result analyzer.Report) error {
	// Обидва файли спочатку готуємо в пам'яті.
	var jsonBytes, htmlBytes []byte
	var err error
	if opts.Save != "" {
		jsonBytes, err = json.MarshalIndent(data, "", "  ")
		if err != nil {
			return fmt.Errorf("підготовка JSON: %w", err)
		}
	}
	if opts.Report != "" {
		htmlBytes, err = report.Render(data, result, opts.Mode, time.Now())
		if err != nil {
			return fmt.Errorf("підготовка HTML: %w", err)
		}
	}
	if opts.Save != "" {
		if err := dataset.WriteNew(opts.Save, jsonBytes); err != nil {
			return err
		}
	}
	if opts.Report != "" {
		if err := dataset.WriteNew(opts.Report, htmlBytes); err != nil {
			if opts.Save != "" {
				return fmt.Errorf("JSON уже збережено у %q, запис HTML не вдався: %w", opts.Save, err)
			}
			return err
		}
	}
	return nil
}

func fail(out io.Writer, code int, message string) int {
	fmt.Fprintln(out, "Помилка:", message)
	return code
}

func printReport(out io.Writer, report analyzer.Report, useColor bool) {
	fmt.Fprintln(out, "Пілот:", report.Driver)
	fmt.Fprintln(out, "Кількість кіл:", len(report.Times))
	fmt.Fprintln(out, "Час кіл:", report.Times)

	fmt.Fprintln(out, "\nРезультат кожного кола")
	for i, time := range report.Times {
		category := time.Category()
		line := fmt.Sprintf("%s – %s", time.Clock(), category)
		fmt.Fprintf(out, "%d. %s\n", i+1, paint(line, category, useColor))
	}

	fmt.Fprintf(out, "\nСумарний час: %s (%d мс)\n", analyzer.FormatDuration(report.Stats.Sum), report.Stats.Sum)
	fmt.Fprintf(out, "Найшвидше коло: %s\n", report.Stats.Min.Clock())
	fmt.Fprintf(out, "Найповільніше коло: %s\n", report.Stats.Max.Clock())
	fmt.Fprintf(out, "Середній час: %s (%.2f мс)\n", analyzer.FormatDuration(int(report.Stats.Average)), report.Stats.Average)

	fmt.Fprintln(out, "\nКількість кіл за категоріями")
	for _, category := range report.Categories {
		line := fmt.Sprintf("%s: %d", category.Name, category.Count)
		fmt.Fprintln(out, paint(line, category.Name, useColor))
	}

	fmt.Fprintln(out, "\nПовторювані значення")
	fmt.Fprintln(out, "Повторні входження за вкладеними циклами:", report.NestedRepeats)
	fmt.Fprintln(out, "Повторні входження за map:", report.MapRepeats)
	if len(report.Repeats) == 0 {
		fmt.Fprintln(out, "Повторів немає.")
	}
	for _, repeat := range report.Repeats {
		fmt.Fprintf(out, "%s – кількість появ: %d\n", repeat.Time.Clock(), repeat.Count)
	}
}

func paint(line, category string, useColor bool) string {
	if !useColor {
		return line
	}
	var color string
	switch category {
	case analyzer.VeryFast:
		color = "\x1b[32m"
	case analyzer.Fast:
		color = "\x1b[36m"
	case analyzer.Medium:
		color = "\x1b[33m"
	case analyzer.Slow:
		color = "\x1b[31m"
	default:
		return line
	}
	return color + line + "\x1b[0m"
}
