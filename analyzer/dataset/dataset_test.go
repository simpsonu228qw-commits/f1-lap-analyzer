package dataset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
)

func sample() Dataset {
	return Dataset{
		SchemaVersion: 1, Variant: 17, Driver: "Max",
		Unit: "ms", Source: "generator", ObtainedAt: "2026-09-21T12:00:00+03:00",
		Values: []int{89540, 108760, 74820, 151230, 89540},
	}
}

func analyze(t *testing.T, data Dataset) analyzer.Report {
	t.Helper()
	series, err := data.Series()
	if err != nil {
		t.Fatal(err)
	}
	result, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestRoundTrip(t *testing.T) {
	zero := int64(0)
	for _, seed := range []*int64{nil, &zero} {
		data := sample()
		data.Seed = seed
		path := filepath.Join(t.TempDir(), "час кіл.json")
		content, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(content), `"seed"`) != (seed != nil) {
			t.Fatal("відсутній seed та seed 0 потрібно розрізняти")
		}
		if err := WriteNew(path, content); err != nil {
			t.Fatal(err)
		}
		loaded, err := ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(data, loaded) {
			t.Fatal("змінилися значення, порядок або метадані")
		}
		first := analyze(t, data)
		second := analyze(t, loaded)
		if !reflect.DeepEqual(first, second) || second.Stats.Sum != 513890 || second.MapRepeats != 1 {
			t.Fatal("після читання отримано неправильний результат")
		}
	}
}

func TestJSONErrors(t *testing.T) {
	raw, err := json.Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	good := string(raw)
	cases := map[string]string{
		"порожній файл":      "",
		"зламаний JSON":      "{",
		"другий документ":    good + "{}",
		"зайвий текст":       good + " текст",
		"зайве поле":         strings.Replace(good, "{", `{"stats":1,`, 1),
		"тип часу":           strings.Replace(good, "89540", `"89540"`, 1),
		"відсутній пілот":    strings.Replace(good, `"driver":"Max",`, "", 1),
		"невірна версія":     strings.Replace(good, `"schemaVersion":1`, `"schemaVersion":2`, 1),
		"чужий варіант":      strings.Replace(good, `"variant":17`, `"variant":1`, 1),
		"без часового поясу": strings.Replace(good, "+03:00", "", 1),
		"некоректна дата":    strings.Replace(good, "2026-09-21", "2026-02-31", 1),
		"чужі одиниці":       strings.Replace(good, `"ms"`, `"s"`, 1),
		"джерело":            strings.Replace(good, "generator", "offline", 1),
		"замалий час":        strings.Replace(good, "89540", "59999", 1),
		"завеликий час":      strings.Replace(good, "89540", "180001", 1),
		"порожнє ім'я":       strings.Replace(good, "Max", "  ", 1),
		"довге ім'я":         strings.Replace(good, "Max", strings.Repeat("я", 101), 1),
		"керівний символ":    strings.Replace(good, "Max", `M\nax`, 1),
		"порожній seed":      strings.Replace(good, "{", `{"seed":null,`, 1),
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			data, err := decode(strings.NewReader(text))
			if err == nil {
				_, err = data.Series()
			}
			if err == nil {
				t.Fatal("очікували відмову")
			}
		})
	}
}

func TestLimits(t *testing.T) {
	for _, count := range []int{4, 5, 100, 101} {
		data := sample()
		data.Values = make([]int, count)
		for i := range data.Values {
			data.Values[i] = 80000
		}
		_, err := data.Series()
		if (err == nil) != (count == 5 || count == 100) {
			t.Errorf("кількість кіл %d, помилка %v", count, err)
		}
	}
	raw, err := json.Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	atLimit := string(raw) + strings.Repeat(" ", maxBytes-len(raw))
	if _, err := decode(strings.NewReader(atLimit)); err != nil {
		t.Fatal(err)
	}
	if _, err := decode(strings.NewReader(atLimit + " ")); err == nil {
		t.Fatal("зайвий байт мав спричинити помилку")
	}
}

func TestWriteNew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "saved.json")
	if err := WriteNew(path, []byte("перший запис")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("другий запис")); err == nil {
		t.Fatal("дозволено перезапис")
	}
	content, err := os.ReadFile(path)
	if err != nil || string(content) != "перший запис" {
		t.Fatal("пошкоджено наявний файл", err)
	}
	if err := WriteNew(filepath.Join(dir, "missing", "out.json"), content); err == nil {
		t.Fatal("очікували помилку для відсутнього каталогу")
	}
}
