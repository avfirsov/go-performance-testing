package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println("🚀 Запуск нагрузочного тестирования...")
	fmt.Println("📊 Тестируем 11 комбинаций версий на 3 размерах данных")
	fmt.Println()

	startTime := time.Now()

	// Запускаем все бенчмарки
	results := RunAllBenchmarks()

	elapsed := time.Since(startTime)

	// Выводим результаты в таблице
	PrintResultsTable(results)

	// Выводим сводку
	PrintSummary(results)

	// Сохраняем в JSON
	filename := fmt.Sprintf("benchmark_results_%s.json", time.Now().Format("2006-01-02_15-04-05"))
	if err := SaveResultsJSON(results, filename); err != nil {
		log.Printf("⚠️  Ошибка сохранения JSON: %v\n", err)
	} else {
		fmt.Printf("\n✅ Результаты сохранены в файл: %s\n", filename)
	}

	fmt.Printf("\n⏱️  Общее время выполнения: %.2f секунд\n", elapsed.Seconds())
}
