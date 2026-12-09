package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
)

func main() {
	// Кольори для виведення в терміналі.
	green := "\x1b[32m"
	blue := "\x1b[36m"
	yellow := "\x1b[33m"
	red := "\x1b[31m"
	reset := "\x1b[0m"

	fmt.Println("Лабораторна робота № 2. Варіант 17. Час кола у Формулі-1")
	fmt.Println("Показник: час кола в мілісекундах. Діапазон: 60000–180000 мс.")
	fmt.Println("\nКатегорії часу кола")
	fmt.Println(green + "Дуже швидке: 60000–79999 мс" + reset)
	fmt.Println(blue + "Швидке: 80000–99999 мс" + reset)
	fmt.Println(yellow + "Середнє: 100000–129999 мс" + reset)
	fmt.Println(red + "Повільне: 130000–180000 мс" + reset)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("\nВведіть кількість кіл (від 5 до 100): ")
	if !scanner.Scan() {
		fmt.Println("Помилка: не вдалося зчитати кількість кіл.")
		return
	}
	count, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Помилка: введіть ціле число.")
		return
	}
	if count < 5 || count > 100 {
		fmt.Println("Помилка: кількість кіл має бути від 5 до 100.")
		return
	}

	fmt.Print("Введіть ім'я або ідентифікатор пілота: ")
	if !scanner.Scan() {
		fmt.Println("Помилка: не вдалося зчитати ім'я пілота.")
		return
	}
	driver := strings.TrimSpace(scanner.Text())
	if driver == "" {
		fmt.Println("Помилка: ім'я або ідентифікатор пілота не може бути порожнім.")
		return
	}

	// Генератор створює час кожного кола в мілісекундах.
	values, err := f1laps.Generate(count, driver)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}
	if len(values) != count {
		fmt.Println("Помилка: отримано неправильну кількість кіл.")
		return
	}
	series, err := analyzer.NewLapSeries(driver, values)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	report, err := series.Analyze()
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	fmt.Println("\nПілот:", report.Driver)
	fmt.Println("Кількість кіл:", len(report.Times))
	fmt.Println("Час кіл, мс:", report.Times)

	categoryColors := map[string]string{
		analyzer.VeryFast: green,
		analyzer.Fast:     blue,
		analyzer.Medium:   yellow,
		analyzer.Slow:     red,
	}

	fmt.Println("\nРезультат кожного кола")
	for i, time := range report.Times {
		category := time.Category()
		fmt.Printf("%d. %s%d мс — %s%s\n", i+1, categoryColors[category], time, category, reset)
	}

	fmt.Printf("\nСумарний час: %d мс\n", report.Stats.Sum)
	fmt.Printf("Найшвидше коло: %d мс\n", report.Stats.Min)
	fmt.Printf("Найповільніше коло: %d мс\n", report.Stats.Max)
	fmt.Printf("Середній час: %.2f мс\n", report.Stats.Average)

	fmt.Println("\nКількість кіл за категоріями")
	for _, category := range report.Categories {
		fmt.Printf("%s%s: %d%s\n", categoryColors[category.Name], category.Name, category.Count, reset)
	}

	fmt.Println("\nПовторювані значення")
	fmt.Println("Повторні входження за вкладеними циклами:", report.NestedRepeats)
	fmt.Println("Повторні входження за map:", report.MapRepeats)
	if len(report.Repeats) == 0 {
		fmt.Println("Повторів немає.")
	}
	for _, repeat := range report.Repeats {
		fmt.Printf("%d мс — кількість появ: %d\n", repeat.Time, repeat.Count)
	}

	fmt.Println("\nЧас кіл у хвилинах, секундах і мілісекундах")
	for i, time := range report.Times {
		fmt.Printf("%d. %s\n", i+1, time.Clock())
	}
}
