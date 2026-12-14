package analyzer

import (
	"fmt"
	"strings"
)

const (
	VeryFast = "Дуже швидке"
	Fast     = "Швидке"
	Medium   = "Середнє"
	Slow     = "Повільне"
)

// LapTime зберігає час одного кола в мілісекундах.
type LapTime int

func (t LapTime) Category() string {
	switch {
	case t < 80000:
		return VeryFast
	case t < 100000:
		return Fast
	case t < 130000:
		return Medium
	default:
		return Slow
	}
}

func (t LapTime) Clock() string {
	if t > 180000 {
		return "перевищення часу"
	}
	return FormatDuration(int(t))
}

// FormatDuration показує також суму заїзду, яка може перевищити три хвилини.
func FormatDuration(ms int) string {
	minutes := ms / 60000
	seconds := (ms % 60000) / 1000
	milliseconds := ms % 1000
	return fmt.Sprintf("%02d:%02d.%03d", minutes, seconds, milliseconds)
}

// String дозволяє fmt.Print / fmt.Printf("%v") автоматично виводити відформатований час.
func (t LapTime) String() string {
	return t.Clock()
}

// LapSeries зберігає перевірені дані одного пілота.
type LapSeries struct {
	driver string
	times  []LapTime
}

type LapStats struct {
	Min     LapTime
	Max     LapTime
	Sum     int
	Average float64
}

type CategoryCount struct {
	Name  string
	Count int
}

type Repeat struct {
	Time  LapTime
	Count int
}

type Report struct {
	Driver        string
	Times         []LapTime
	Stats         LapStats
	Categories    []CategoryCount
	Repeats       []Repeat
	NestedRepeats int
	MapRepeats    int
}

func NewLapSeries(driver string, values []int) (LapSeries, error) {
	driver = strings.TrimSpace(driver)
	if driver == "" {
		return LapSeries{}, fmt.Errorf("ім'я або ідентифікатор пілота не може бути порожнім.")
	}
	if len(values) < 5 || len(values) > 100 {
		return LapSeries{}, fmt.Errorf("кількість кіл має бути від 5 до 100.")
	}
	times := make([]LapTime, len(values))
	for i, value := range values {
		if value < 60000 || value > 180000 {
			return LapSeries{}, fmt.Errorf("час кола має бути від 60000 до 180000 мс.")
		}
		times[i] = LapTime(value)
	}
	return LapSeries{driver: driver, times: times}, nil
}

func (s LapSeries) Analyze() (Report, error) {
	if len(s.times) == 0 {
		return Report{}, fmt.Errorf("немає кіл для аналізу.")
	}
	times := make([]LapTime, len(s.times))
	copy(times, s.times)
	repeats, mapCount := findRepeats(times)
	nestedCount := countRepeatsNested(times)
	if nestedCount != mapCount {
		return Report{}, fmt.Errorf("способи підрахунку повторів дали різні результати.")
	}
	return Report{
		Driver:        s.driver,
		Times:         times,
		Stats:         calculateStats(times),
		Categories:    countCategories(times),
		Repeats:       repeats,
		NestedRepeats: nestedCount,
		MapRepeats:    mapCount,
	}, nil
}

func calculateStats(times []LapTime) LapStats {
	stats := LapStats{Min: times[0], Max: times[0]}
	for _, time := range times {
		if time < stats.Min {
			stats.Min = time
		}
		if time > stats.Max {
			stats.Max = time
		}
		stats.Sum += int(time)
	}
	stats.Average = float64(stats.Sum) / float64(len(times))
	return stats
}

func countCategories(times []LapTime) []CategoryCount {
	counts := make(map[string]int)
	for _, time := range times {
		counts[time.Category()]++
	}
	order := []string{VeryFast, Fast, Medium, Slow}
	categories := make([]CategoryCount, 0, len(order))
	for _, name := range order {
		categories = append(categories, CategoryCount{Name: name, Count: counts[name]})
	}
	return categories
}

func countRepeatsNested(times []LapTime) int {
	repeats := 0
	for i, time := range times {
		for j := 0; j < i; j++ {
			if times[j] == time {
				repeats++
				// Це входження вже враховано.
				break
			}
		}
	}
	return repeats
}

func findRepeats(times []LapTime) ([]Repeat, int) {
	counts := make(map[LapTime]int)
	for _, time := range times {
		counts[time]++
	}

	// Другий прохід зберігає порядок першої появи значень.
	var repeats []Repeat
	repeatCount := 0
	for _, time := range times {
		if counts[time] > 1 {
			repeats = append(repeats, Repeat{Time: time, Count: counts[time]})
			repeatCount += counts[time] - 1
			delete(counts, time)
		}
	}
	return repeats, repeatCount
}
