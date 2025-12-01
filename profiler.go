package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// BenchmarkResult содержит результаты одного бенчмарка
type BenchmarkResult struct {
	Version       string  `json:"version"`
	Size          string  `json:"size"`
	SpecCount     int     `json:"spec_count"`
	Duration      int64   `json:"duration_ns"`
	DurationMs    float64 `json:"duration_ms"`
	AllocBytes    uint64  `json:"alloc_bytes"`
	AllocMB       float64 `json:"alloc_mb"`
	TotalAllocs   uint64  `json:"total_allocs"`
	HeapAllocMB   float64 `json:"heap_alloc_mb"`
	HeapObjectsMB float64 `json:"heap_objects_mb"`
}

// RunProfiledBenchmark запускает функцию с профилированием
func RunProfiledBenchmark(version, sizeName string, specCount int, fn func([]Spec)) BenchmarkResult {
	// Генерируем данные
	specs := GenerateSpecsWithSeed(specCount, charDensity, 42)

	// Определяем количество итераций в зависимости от размера
	iterations := 1000
	if specCount > 100 {
		iterations = 100
	}
	if specCount > 1000 {
		iterations = 10
	}

	// Принудительный GC перед тестом
	runtime.GC()

	// Снимаем начальные метрики памяти
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	// Подготавливаем копии данных ДО замера времени
	specsCopies := make([][]Spec, iterations)
	for i := 0; i < iterations; i++ {
		specsCopies[i] = make([]Spec, len(specs))
		copy(specsCopies[i], specs)
	}

	// Запускаем функцию много раз и замеряем ТОЛЬКО время выполнения
	start := time.Now()
	for i := 0; i < iterations; i++ {
		fn(specsCopies[i])
	}
	totalDuration := time.Since(start)
	avgDuration := totalDuration / time.Duration(iterations)

	// Снимаем конечные метрики памяти
	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)

	// Вычисляем разницу (делим на количество итераций для среднего)
	allocBytes := (m2.TotalAlloc - m1.TotalAlloc) / uint64(iterations)
	totalAllocs := (m2.Mallocs - m1.Mallocs) / uint64(iterations)
	heapAllocMB := float64(m2.HeapAlloc) / 1024 / 1024
	heapObjectsMB := float64(m2.HeapObjects) / 1024 / 1024

	return BenchmarkResult{
		Version:       version,
		Size:          sizeName,
		SpecCount:     specCount,
		Duration:      avgDuration.Nanoseconds(),
		DurationMs:    float64(avgDuration.Nanoseconds()) / 1e6,
		AllocBytes:    allocBytes,
		AllocMB:       float64(allocBytes) / 1024 / 1024,
		TotalAllocs:   totalAllocs,
		HeapAllocMB:   heapAllocMB,
		HeapObjectsMB: heapObjectsMB,
	}
}

// RunAllBenchmarks запускает все бенчмарки и возвращает результаты
func RunAllBenchmarks() []BenchmarkResult {
	var results []BenchmarkResult

	sizes := []struct {
		name  string
		count int
	}{
		{"Small", 15},
		{"Medium", 150},
		{"Large", 1500},
	}

	versions := []struct {
		name string
		fn   func([]Spec)
	}{
		{"Original", func(specs []Spec) { MakeBucketSpecOriginal(specs) }},
		{"1a", func(specs []Spec) { MakeBucketSpec1a(specs) }},
		{"1b", func(specs []Spec) { MakeBucketSpec1b(specs) }},
		{"2", func(specs []Spec) { MakeBucketSpec2(specs) }},
		{"3", func(specs []Spec) { MakeBucketSpec3(specs) }},
		{"1a+2+3", func(specs []Spec) { MakeBucketSpec1a2_3(specs) }},
		{"1b+2+3", func(specs []Spec) { MakeBucketSpec1b2_3(specs) }},
		{"1a+3", func(specs []Spec) { MakeBucketSpec1a_3(specs) }},
		{"1b+3", func(specs []Spec) { MakeBucketSpec1b_3(specs) }},
		{"1a+2", func(specs []Spec) { MakeBucketSpec1a_2(specs) }},
		{"1b+2", func(specs []Spec) { MakeBucketSpec1b_2(specs) }},
		{"2+3", func(specs []Spec) { MakeBucketSpec2_3(specs) }},
	}

	total := len(sizes) * len(versions)
	current := 0

	for _, size := range sizes {
		for _, version := range versions {
			current++
			fmt.Printf("Running [%d/%d] %s - %s...\n", current, total, version.name, size.name)

			result := RunProfiledBenchmark(version.name, size.name, size.count, version.fn)
			results = append(results, result)
		}
	}

	return results
}

// PrintResultsTable выводит результаты в виде таблицы
func PrintResultsTable(results []BenchmarkResult) {
	fmt.Println("\n" + strings.Repeat("=", 120))
	fmt.Println("РЕЗУЛЬТАТЫ НАГРУЗОЧНОГО ТЕСТИРОВАНИЯ")
	fmt.Println(strings.Repeat("=", 120))

	// Заголовок таблицы
	fmt.Printf("%-15s %-10s %-12s %-15s %-15s %-15s %-15s\n",
		"Версия", "Размер", "Specs", "Время (ms)", "Память (MB)", "Аллокаций", "Heap (MB)")
	fmt.Println(strings.Repeat("-", 120))

	// Группируем по размерам
	sizeGroups := make(map[string][]BenchmarkResult)
	for _, r := range results {
		sizeGroups[r.Size] = append(sizeGroups[r.Size], r)
	}

	for _, sizeName := range []string{"Small", "Medium", "Large"} {
		if group, exists := sizeGroups[sizeName]; exists {
			fmt.Printf("\n=== %s (%d specs) ===\n", sizeName, group[0].SpecCount)
			for _, r := range group {
				fmt.Printf("%-15s %-10s %-12d %-15.3f %-15.3f %-15d %-15.3f\n",
					r.Version, r.Size, r.SpecCount, r.DurationMs, r.AllocMB, r.TotalAllocs, r.HeapAllocMB)
			}
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 120))
}

// SaveResultsJSON сохраняет результаты в JSON файл
func SaveResultsJSON(results []BenchmarkResult, filename string) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// PrintSummary выводит сводку по лучшим результатам
func PrintSummary(results []BenchmarkResult) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("СВОДКА: ЛУЧШИЕ РЕЗУЛЬТАТЫ ПО КАТЕГОРИЯМ")
	fmt.Println(strings.Repeat("=", 80))

	// Группируем по размерам
	sizeGroups := make(map[string][]BenchmarkResult)
	for _, r := range results {
		sizeGroups[r.Size] = append(sizeGroups[r.Size], r)
	}

	for _, sizeName := range []string{"Small", "Medium", "Large"} {
		if group, exists := sizeGroups[sizeName]; exists {
			fmt.Printf("\n=== %s (%d specs) ===\n", sizeName, group[0].SpecCount)

			// Находим лучшие по времени
			bestTime := group[0]
			for _, r := range group {
				if r.Duration < bestTime.Duration {
					bestTime = r
				}
			}
			fmt.Printf("⚡ Самая быстрая: %s (%.3f ms)\n", bestTime.Version, bestTime.DurationMs)

			// Находим лучшие по памяти
			bestMem := group[0]
			for _, r := range group {
				if r.AllocBytes < bestMem.AllocBytes {
					bestMem = r
				}
			}
			fmt.Printf("💾 Меньше всего памяти: %s (%.3f MB)\n", bestMem.Version, bestMem.AllocMB)

			// Находим лучшие по количеству аллокаций
			bestAllocs := group[0]
			for _, r := range group {
				if r.TotalAllocs < bestAllocs.TotalAllocs {
					bestAllocs = r
				}
			}
			fmt.Printf("🔢 Меньше всего аллокаций: %s (%d)\n", bestAllocs.Version, bestAllocs.TotalAllocs)
		}
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
}
