package analyzer

import (
	"slices"
	"testing"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name          string
		values        []int
		stats         LapStats
		categories    []CategoryCount
		repeats       []Repeat
		repeatEntries int
	}{
		{
			name:   "п'ять кіл і один повтор",
			values: []int{89540, 89540, 151230, 74820, 108760},
			stats:  LapStats{Min: 74820, Max: 151230, Sum: 513890, Average: 102778},
			categories: []CategoryCount{
				{Name: VeryFast, Count: 1}, {Name: Fast, Count: 2},
				{Name: Medium, Count: 1}, {Name: Slow, Count: 1},
			},
			repeats:       []Repeat{{Time: 89540, Count: 2}},
			repeatEntries: 1,
		},
		{
			name:   "межі категорій без повторів",
			values: []int{60000, 79999, 80000, 99999, 100000, 129999, 130000, 180000},
			stats:  LapStats{Min: 60000, Max: 180000, Sum: 859997, Average: 107499.625},
			categories: []CategoryCount{
				{Name: VeryFast, Count: 2}, {Name: Fast, Count: 2},
				{Name: Medium, Count: 2}, {Name: Slow, Count: 2},
			},
		},
		{
			name:   "кілька повторів у порядку першої появи",
			values: []int{151230, 89540, 74820, 89540, 151230, 151230},
			stats:  LapStats{Min: 74820, Max: 151230, Sum: 707590, Average: 707590.0 / 6},
			categories: []CategoryCount{
				{Name: VeryFast, Count: 1}, {Name: Fast, Count: 2},
				{Name: Medium, Count: 0}, {Name: Slow, Count: 3},
			},
			repeats:       []Repeat{{Time: 151230, Count: 3}, {Time: 89540, Count: 2}},
			repeatEntries: 3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewLapSeries("  Max  ", tc.values)
			if err != nil {
				t.Fatal(err)
			}
			report, err := series.Analyze()
			if err != nil {
				t.Fatal(err)
			}
			if report.Driver != "Max" || len(report.Times) != len(tc.values) {
				t.Errorf("отримали %q і %d кіл, очікували Max і %d кіл", report.Driver, len(report.Times), len(tc.values))
			}
			if report.Stats != tc.stats {
				t.Errorf("статистика = %+v, очікували %+v", report.Stats, tc.stats)
			}
			if !slices.Equal(report.Categories, tc.categories) {
				t.Errorf("категорії = %+v, очікували %+v", report.Categories, tc.categories)
			}
			if !slices.Equal(report.Repeats, tc.repeats) {
				t.Errorf("повтори = %+v, очікували %+v", report.Repeats, tc.repeats)
			}
			if report.NestedRepeats != tc.repeatEntries || report.MapRepeats != tc.repeatEntries {
				t.Errorf("повторних входжень за циклами %d, за map %d, очікували %d в обох випадках",
					report.NestedRepeats, report.MapRepeats, tc.repeatEntries)
			}
		})
	}
}

func TestNewLapSeriesRejectsInvalidData(t *testing.T) {
	valid := []int{60000, 80000, 100000, 130000, 180000}
	tests := []struct {
		name   string
		driver string
		values []int
	}{
		{"порожній набір", "Max", nil},
		{"замало кіл", "Max", valid[:4]},
		{"забагато кіл", "Max", make([]int, 101)},
		{"час нижче мінімуму", "Max", []int{59999, 80000, 100000, 130000, 180000}},
		{"час вище максимуму", "Max", []int{60000, 80000, 100000, 130000, 180001}},
		{"порожнє ім'я", "   ", valid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewLapSeries(tc.driver, tc.values); err == nil {
				t.Error("очікували помилку, отримали nil")
			}
		})
	}
}

func TestLapSeriesCopiesTimes(t *testing.T) {
	values := []int{74820, 89540, 89540, 108760, 151230}
	series, err := NewLapSeries("Max", values)
	if err != nil {
		t.Fatal(err)
	}
	values[0] = 180000

	first, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	if first.Times[0] != 74820 {
		t.Fatalf("перше коло = %d мс, очікували 74820 мс", first.Times[0])
	}
	first.Times[0] = 180000

	second, err := series.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	if second.Times[0] != 74820 {
		t.Errorf("перше коло після зміни звіту = %d мс, очікували 74820 мс", second.Times[0])
	}
}
