package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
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
	for _, v := range values {
		if v < 60000 || v > 180000 {
			fmt.Println("Помилка: час кола має бути від 60000 до 180000 мс.")
			return
		}
	}

	fmt.Println("\nПілот:", driver)
	fmt.Println("Кількість кіл:", count)
	fmt.Println("Час кіл, мс:", values)

	// Шукаємо мінімум, максимум і суму.
	min := values[0]
	max := values[0]
	sum := 0

	for _, v := range values {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		sum += v
	}

	// Перетворюємо числа на float64, щоб середнє могло бути дробовим.
	avg := float64(sum) / float64(len(values))

	categoryCounts := make(map[string]int)
	categoryColors := map[string]string{
		"Дуже швидке": green,
		"Швидке":      blue,
		"Середнє":     yellow,
		"Повільне":    red,
	}

	fmt.Println("\nРезультат кожного кола")
	for i, v := range values {
		category := lapCategory(v)
		categoryCounts[category]++
		fmt.Printf("%d. %s%d мс — %s%s\n", i+1, categoryColors[category], v, category, reset)
	}

	fmt.Printf("\nСумарний час: %d мс\n", sum)
	fmt.Printf("Найшвидше коло: %d мс\n", min)
	fmt.Printf("Найповільніше коло: %d мс\n", max)
	fmt.Printf("Середній час: %.2f мс\n", avg)

	fmt.Println("\nКількість кіл за категоріями")
	categoryOrder := []string{"Дуже швидке", "Швидке", "Середнє", "Повільне"}
	for _, category := range categoryOrder {
		fmt.Printf("%s%s: %d%s\n", categoryColors[category], category, categoryCounts[category], reset)
	}

	nestedCount := countRepeatsNested(values)
	mapCount, frequencies := countRepeatsMap(values)
	fmt.Println("\nПовторювані значення")
	fmt.Println("Повторні входження за вкладеними циклами:", nestedCount)
	fmt.Println("Повторні входження за map:", mapCount)
	if nestedCount != mapCount {
		fmt.Println("Помилка: способи підрахунку повторів дали різні результати.")
		return
	}
	if mapCount == 0 {
		fmt.Println("Повторів немає.")
	}
	shown := make(map[int]bool)
	for _, v := range values {
		if frequencies[v] > 1 && !shown[v] {
			fmt.Printf("%d мс — кількість появ: %d\n", v, frequencies[v])
			shown[v] = true
		}
	}

	fmt.Println("\nЧас кіл у хвилинах, секундах і мілісекундах")
	for i, v := range values {
		minutes := v / 60000
		seconds := (v % 60000) / 1000
		milliseconds := v % 1000
		fmt.Printf("%d. %02d:%02d.%03d\n", i+1, minutes, seconds, milliseconds)
	}
}

func lapCategory(time int) string {
	switch {
	case time < 80000:
		return "Дуже швидке"
	case time < 100000:
		return "Швидке"
	case time < 130000:
		return "Середнє"
	default:
		return "Повільне"
	}
}

func countRepeatsNested(values []int) int {
	repeats := 0
	for i, value := range values {
		for j := 0; j < i; j++ {
			if values[j] == value {
				repeats++
				// Це входження вже враховано.
				break
			}
		}
	}
	return repeats
}

func countRepeatsMap(values []int) (int, map[int]int) {
	repeats := 0
	frequencies := make(map[int]int)
	for _, value := range values {
		frequencies[value]++
		if frequencies[value] > 1 {
			repeats++
		}
	}
	return repeats, frequencies
}
