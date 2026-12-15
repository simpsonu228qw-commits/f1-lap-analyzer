package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
)

type options struct {
	Mode    string
	Count   int
	Driver  string
	Seed    *int64
	Input   string
	Save    string
	Report  string
	NoColor bool
}

func printAnalyzeHelp(out io.Writer) {
	fmt.Fprintln(out, `analyze [--mode online] --count 5 --subject "Max" [--seed 42] [--save dataset.json]
analyze --mode offline [--input dataset.json]
  online     типовий режим, дані від навчального генератора
  --count    кількість кіл від 5 до 100
  --subject  ім'я пілота до 100 символів
  --seed     початкове число генератора, у тому числі 0
  --save     зберегти початкові значення у новому JSON
  offline    читання JSON без генератора, без --count, --subject, --seed і --save
  --input    тільки offline, типовий шлях dataset.json у поточній папці
В обох режимах можна додати
  --report   шлях нового HTML-звіту
  --no-color вимкнути ANSI-кольори в терміналі
Наявні файли не перезаписуються. Для повторного запуску виберіть нове ім'я.`)
}

func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.Mode, "mode", "online", "джерело даних")
	flags.IntVar(&opts.Count, "count", 0, "кількість кіл")
	flags.StringVar(&opts.Driver, "subject", "", "ім'я пілота")
	seed := flags.Int64("seed", 0, "початкове число генератора")
	flags.StringVar(&opts.Input, "input", "dataset.json", "вхідний JSON")
	flags.StringVar(&opts.Save, "save", "", "новий JSON")
	flags.StringVar(&opts.Report, "report", "", "новий HTML")
	flags.BoolVar(&opts.NoColor, "no-color", false, "вимкнути кольори")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("зайвий аргумент %q", flags.Arg(0))
	}

	// Visit показує, які прапорці користувач справді передав, навіть якщо --seed 0.
	provided := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})
	if provided["seed"] {
		opts.Seed = seed
	}
	for _, name := range []string{"input", "save", "report"} {
		if provided[name] && strings.TrimSpace(flags.Lookup(name).Value.String()) == "" {
			return opts, fmt.Errorf("вкажіть непорожній шлях для --%s", name)
		}
	}

	switch opts.Mode {
	case "online":
		if provided["input"] {
			return opts, fmt.Errorf("--input дозволено тільки в offline")
		}
		if !provided["count"] || !provided["subject"] {
			return opts, fmt.Errorf("потрібні прапорці --count і --subject")
		}
		if opts.Count < 5 || opts.Count > 100 {
			return opts, fmt.Errorf("кількість кіл має бути від 5 до 100")
		}
		if err := dataset.ValidateDriver(opts.Driver); err != nil {
			return opts, err
		}
		opts.Driver = strings.TrimSpace(opts.Driver)
	case "offline":
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if provided[name] {
				return opts, fmt.Errorf("--%s заборонено в offline", name)
			}
		}
	default:
		return opts, fmt.Errorf("невідомий режим %q, оберіть online або offline", opts.Mode)
	}

	if opts.Save != "" && opts.Report != "" {
		savePath, err := filepath.Abs(opts.Save)
		if err != nil {
			return opts, err
		}
		reportPath, err := filepath.Abs(opts.Report)
		if err != nil {
			return opts, err
		}
		if savePath == reportPath || (runtime.GOOS == "windows" && strings.EqualFold(savePath, reportPath)) {
			return opts, fmt.Errorf("для --save і --report потрібні різні шляхи")
		}
	}
	return opts, nil
}
