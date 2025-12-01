package main

import (
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"time"
)

func main() {
	fmt.Println("🚀 Запуск нагрузочного тестирования...")
	fmt.Println("📊 Тестируем 11 комбинаций версий на 3 размерах данных")
	fmt.Println()

	// Включаем CPU профилирование
	f, err := os.Create("cpu.prof")
	if err != nil {
		log.Printf("⚠️  Не удалось создать cpu.prof: %v\n", err)
	} else {
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
		defer f.Close()
		fmt.Println("🔍 CPU профилирование включено (cpu.prof)")
	}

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
	fmt.Println("\n💡 Для анализа CPU профиля выполните:")
	fmt.Println("   go tool pprof cpu.prof")
	fmt.Println("   (pprof) top10")
	fmt.Println("   (pprof) list MakeBucketSpec")
}
