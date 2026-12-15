package report

import (
	"html"
	"strings"
	"testing"
	"time"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
)

func exampleHTML(t *testing.T, driver string, values []int) string {
	t.Helper()
	data := dataset.Dataset{
		SchemaVersion: 1, Variant: 17, Driver: driver, Values: values,
		Source: "generator", Unit: "ms", ObtainedAt: "2026-09-21T10:30:00+03:00",
	}
	series, err := data.Series()
	if err != nil {
		t.Fatal(err)
	}
	result, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC)
	body, err := Render(data, result, "offline", now)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestReport(t *testing.T) {
	body := exampleHTML(t, "Max", []int{89540, 108760, 74820, 151230, 89540})
	for _, want := range []string{
		`lang="uk"`, "Варіант 17", "Max", "offline", "generator",
		"2026-09-21T10:30:00+03:00", "2026-09-22T12:00:00Z",
		"08:33.890", "513890 мс", "102778.00 мс", "74820 мс", "151230 мс",
		"<td>89540</td><td class=\"number\">2</td>", "Повторних входжень — 1",
	} {
		if !strings.Contains(html.UnescapeString(body), want) {
			t.Errorf("у звіті немає %q", want)
		}
	}
}

func TestNoRepeatsAndEscaping(t *testing.T) {
	values := []int{60000, 61000, 62000, 63000, 64001}
	for _, name := range []string{
		strings.Repeat("Я", 100),
		`<b>Тест</b> & "дані"`,
		`<script>document.title='НЕБЕЗПЕЧНО'</script>`,
	} {
		body := exampleHTML(t, name, values)
		if !strings.Contains(html.UnescapeString(body), name) || strings.Contains(body, "<script>") || strings.Contains(body, "<b>Тест") {
			t.Error("ім'я має відображатися як звичайний текст")
		}
		if !strings.Contains(body, "<title>Час кола у Формулі-1</title>") ||
			!strings.Contains(body, "Повторів немає.") || strings.Count(body, `value="0"`) != 3 ||
			!strings.Contains(body, "62000.20 мс") {
			t.Error("перевірте заголовок, повтори, нульові категорії й округлення")
		}
	}
}

func TestTemplateErrors(t *testing.T) {
	for _, bad := range []string{"{{if}}", "початок {{.UnknownField}}"} {
		content, err := renderTemplate(bad, page{})
		if err == nil || len(content) != 0 {
			t.Fatal("пошкоджений шаблон не повинен повертати готовий документ")
		}
	}
}
