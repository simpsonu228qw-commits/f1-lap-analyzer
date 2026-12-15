package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
)

func execute(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, diagnostic bytes.Buffer
	code := run(args, &out, &diagnostic)
	if code != want {
		t.Fatalf("%v: код %d, очікувався %d, %s", args, code, want, diagnostic.String())
	}
	if code == 0 {
		if diagnostic.Len() != 0 || out.Len() == 0 {
			t.Fatal("некоректне виведення успішної команди")
		}
		return out.String()
	}
	if out.Len() != 0 || diagnostic.Len() == 0 {
		t.Fatal("очікувалася лише помилка у stderr")
	}
	return diagnostic.String()
}

func TestOnlineOffline(t *testing.T) {
	t.Chdir(t.TempDir())
	execute(t, 0, "help")
	execute(t, 0, "analyze", "-h")
	execute(t, 0, "version")
	args := []string{"--", "analyze", "--count", "5", "--subject", "Max", "--seed", "0", "--no-color"}
	original := execute(t, 0, args...)
	if strings.Contains(original, "\x1b") || !strings.Contains(original, "08:33.890 (513890 мс)") {
		t.Fatal("помилка формату часу або кольору", original)
	}
	online := execute(t, 0, append(args, "--mode", "online", "--save", "dataset.json", "--report", "online.html")...)
	offline := execute(t, 0, "analyze", "--mode", "offline", "--no-color")
	explicit := execute(t, 0, "analyze", "--mode", "offline", "--input", "dataset.json",
		"--report", "звіт заїзду.html", "--no-color")
	if original != online || offline != online || explicit != online {
		t.Fatal("результати аналізу різні")
	}
	for _, path := range []string{"online.html", "звіт заїзду.html"} {
		body, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(body), "513890 мс") {
			t.Fatal("не отримано HTML із сумою", path, err)
		}
	}
	data, err := dataset.ReadFile("dataset.json")
	if err != nil || data.Seed == nil || *data.Seed != 0 {
		t.Fatal("втрачено seed 0", err)
	}
}

func TestOfflineSkipsGenerator(t *testing.T) {
	t.Chdir(t.TempDir())
	execute(t, 0, "analyze", "--count", "5", "--subject", "Max", "--save", "dataset.json")
	calls := 0
	generator := func(opts options) (dataset.Dataset, error) {
		calls++
		return dataset.Dataset{}, nil
	}
	opts := options{Mode: "offline", Input: "dataset.json"}
	data, err := getData(opts, generator)
	if err != nil || data.Seed != nil || len(data.Values) != 5 {
		t.Fatal("не вдалося прочитати набір без seed", err)
	}
	opts.Input = "missing.json"
	if _, err := getData(opts, generator); err == nil {
		t.Fatal("очікувалася помилка читання")
	}
	if calls != 0 {
		t.Fatalf("генератор викликано %d разів", calls)
	}
}

func TestInvalidLapFromFile(t *testing.T) {
	message := execute(t, 1, "analyze", "--mode", "offline", "--input", "analyzer/testdata/invalid.json")
	if !strings.Contains(message, "60000") || !strings.Contains(message, "invalid.json") {
		t.Fatal("потрібен шлях і допустимий діапазон часу", message)
	}
}

func TestInvalidFlags(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, args := range [][]string{
		{"--mode", "local"}, {"--mode", "offline", "--count=0"},
		{"--mode", "offline", "--subject="}, {"--mode", "offline", "--seed=0"},
		{"--mode", "offline", "--save", "copy.json"}, {"--mode", "offline", "--input="},
		{"--mode", "offline", "--report", " "}, {"--count", "4", "--subject", "Max"},
		{"--count", "101", "--subject", "Max"}, {"--count", "5", "--subject", " "},
		{"--count", "5", "--subject", "Max", "--input", "dataset.json"},
		{"--count", "5", "--subject", "Max", "--save="},
		{"--count", "5", "--subject", "Max", "--save", "same", "--report", "./same"},
		{"--count", "5", "--subject", "Max", "extra"}, {"--other"},
	} {
		execute(t, 2, append([]string{"analyze"}, args...)...)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatal("після помилки аргументів очікувалася порожня папка", err)
	}
}

func TestFileErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	execute(t, 1, "analyze", "--mode", "offline")
	execute(t, 1, "analyze", "--mode", "offline", "--input", ".")
	execute(t, 1, "analyze", "--count", "5", "--subject", "Max", "--save", "missing/file.json")
	message := execute(t, 1, "analyze", "--count", "5", "--subject", "Max",
		"--save", "saved.json", "--report", "missing/report.html")
	if !strings.Contains(message, "JSON уже збережено") || !strings.Contains(message, "saved.json") {
		t.Fatal("потрібне повідомлення про збережений JSON", message)
	}
	execute(t, 0, "analyze", "--mode", "offline", "--input", "saved.json")
	before, err := os.ReadFile("saved.json")
	if err != nil {
		t.Fatal(err)
	}
	execute(t, 1, "analyze", "--mode", "offline", "--input", "saved.json", "--report", "saved.json")
	after, err := os.ReadFile("saved.json")
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("змінено вхідний файл", err)
	}
}
