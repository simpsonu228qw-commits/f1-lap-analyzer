// Package dataset описує первинні дані для повторного аналізу кіл.
package dataset

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
)

const Variant = 17
const SchemaVersion = 1

type Dataset struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Driver        string `json:"driver"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	ObtainedAt    string `json:"obtainedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Values        []int  `json:"values"`
}

// Ці правила спільні для прапорця --subject та імені з файла.
func ValidateDriver(driver string) error {
	if strings.TrimSpace(driver) == "" {
		return fmt.Errorf("ім'я пілота не може бути порожнім")
	}
	if utf8.RuneCountInString(strings.TrimSpace(driver)) > 100 {
		return fmt.Errorf("ім'я пілота має містити до 100 символів")
	}
	for _, symbol := range driver {
		if unicode.IsControl(symbol) {
			return fmt.Errorf("ім'я пілота не може містити керівні символи")
		}
	}
	return nil
}

// Series перевіряє метадані. Кількість і час кожного кола перевіряє analyzer.
func (d Dataset) Series() (analyzer.LapSeries, error) {
	if d.SchemaVersion != SchemaVersion {
		return analyzer.LapSeries{}, fmt.Errorf("потрібна версія схеми %d", SchemaVersion)
	}
	if d.Variant != Variant {
		return analyzer.LapSeries{}, fmt.Errorf("потрібен варіант %d", Variant)
	}
	if d.Unit != "ms" || d.Source != "generator" {
		return analyzer.LapSeries{}, fmt.Errorf("очікуються одиниці ms і джерело generator")
	}
	if _, err := time.Parse(time.RFC3339, d.ObtainedAt); err != nil {
		return analyzer.LapSeries{}, fmt.Errorf("obtainedAt має містити дату й час із часовим поясом у форматі RFC 3339")
	}
	if err := ValidateDriver(d.Driver); err != nil {
		return analyzer.LapSeries{}, err
	}
	return analyzer.NewLapSeries(d.Driver, d.Values)
}
