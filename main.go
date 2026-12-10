package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
)

const appName = "f1-lap-analyzer"
const appVersion = "0.3.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	// Підтримуємо go run . -- analyze і запуск готового файла без --.
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return fail(stderr, 2, "вкажіть команду analyze, help або version")
	}

	switch args[0] {
	case "help":
		if len(args) != 1 {
			return fail(stderr, 2, "команда help не приймає додаткових аргументів")
		}
		fmt.Fprintln(stdout, appName, "— варіант 17, час кола у Формулі-1")
		fmt.Fprintln(stdout, "Команди: analyze, help, version")
		printAnalyzeHelp(stdout)
	case "version":
		if len(args) != 1 {
			return fail(stderr, 2, "команда version не приймає додаткових аргументів")
		}
		fmt.Fprintln(stdout, appName, appVersion)
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	default:
		return fail(stderr, 2, fmt.Sprintf("невідома команда %q", args[0]))
	}
	return 0
}

func printAnalyzeHelp(out io.Writer) {
	fmt.Fprintln(out, "analyze --count 5 --subject \"Max\" [--seed 42] [--no-color]")
	fmt.Fprintln(out, "  --count     кількість кіл від 5 до 100")
	fmt.Fprintln(out, "  --subject   ім'я або ідентифікатор пілота до 100 символів")
	fmt.Fprintln(out, "  --seed      початкове число для повторюваної генерації")
	fmt.Fprintln(out, "  --no-color  вимкнути ANSI-кольори")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	count := flags.Int("count", 0, "кількість кіл")
	subject := flags.String("subject", "", "ім'я або ідентифікатор пілота")
	seed := flags.Int64("seed", 0, "початкове число генератора")
	noColor := flags.Bool("no-color", false, "вимкнути кольори")

	err := flags.Parse(args)
	if err == flag.ErrHelp {
		printAnalyzeHelp(stdout)
		return 0
	}
	if err != nil {
		return fail(stderr, 2, fmt.Sprintf("некоректні прапорці: %q", err.Error()))
	}
	if flags.NArg() != 0 {
		return fail(stderr, 2, fmt.Sprintf("зайвий аргумент %q", flags.Arg(0)))
	}

	provided := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})
	if !provided["count"] || !provided["subject"] {
		return fail(stderr, 2, "потрібні прапорці --count і --subject")
	}
	if *count < 5 || *count > 100 {
		return fail(stderr, 2, "кількість кіл має бути від 5 до 100")
	}
	driver := strings.TrimSpace(*subject)
	if driver == "" {
		return fail(stderr, 2, "ім'я або ідентифікатор пілота не може бути порожнім")
	}
	if utf8.RuneCountInString(driver) > 100 {
		return fail(stderr, 2, "ім'я або ідентифікатор пілота має містити до 100 символів")
	}
	for _, symbol := range driver {
		if unicode.IsControl(symbol) {
			return fail(stderr, 2, "ім'я пілота не може містити керівні символи")
		}
	}

	var values []int
	if provided["seed"] {
		values, err = f1laps.GenerateWithSeed(*count, driver, *seed)
	} else {
		values, err = f1laps.Generate(*count, driver)
	}
	if err != nil {
		return fail(stderr, 1, fmt.Sprintf("помилка генератора: %q", err.Error()))
	}
	if len(values) != *count {
		return fail(stderr, 1, "генератор повернув неправильну кількість кіл")
	}

	series, err := analyzer.NewLapSeries(driver, values)
	if err != nil {
		return fail(stderr, 1, err.Error())
	}
	report, err := series.Analyze()
	if err != nil {
		return fail(stderr, 1, err.Error())
	}
	printReport(stdout, report, !*noColor)
	return 0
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

	fmt.Fprintf(out, "\nСумарний час: %s\n", analyzer.LapTime(report.Stats.Sum).Clock())
	fmt.Fprintf(out, "Найшвидше коло: %s\n", report.Stats.Min.Clock())
	fmt.Fprintf(out, "Найповільніше коло: %s\n", report.Stats.Max.Clock())
	fmt.Fprintf(out, "Середній час: %s\n", analyzer.LapTime(report.Stats.Average).Clock())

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
