package main

import (
	"testing"
)

// Пустой тест для активации бенчмарков
func TestDummy(t *testing.T) {}

// Размеры для тестирования
var sizes = []struct {
	name string
	size int
}{
	{"Small", 15},   // 10-20
	{"Medium", 150}, // 100-200
	{"Large", 1500}, // 1000-2000
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ ОРИГИНАЛЬНОЙ ВЕРСИИ
// ============================================================================

func BenchmarkOriginal(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Копируем данные для каждой итерации
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpecOriginal(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ ВЕРСИИ 1А
// ============================================================================

func Benchmark1a(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1a(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ ВЕРСИИ 1Б
// ============================================================================

func Benchmark1b(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1b(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ ВЕРСИИ 2
// ============================================================================

func Benchmark2(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec2(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ ВЕРСИИ 3
// ============================================================================

func Benchmark3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec3(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1А+2+3
// ============================================================================

func Benchmark1a2_3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1a2_3(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1Б+2+3
// ============================================================================

func Benchmark1b2_3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1b2_3(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1А+3
// ============================================================================

func Benchmark1a_3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1a_3(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1Б+3
// ============================================================================

func Benchmark1b_3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1b_3(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1А+2
// ============================================================================

func Benchmark1a_2(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1a_2(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 1Б+2
// ============================================================================

func Benchmark1b_2(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec1b_2(specsCopy)
			}
		})
	}
}

// ============================================================================
// БЕНЧМАРКИ ДЛЯ КОМБИНАЦИИ 2+3
// ============================================================================

func Benchmark2_3(b *testing.B) {
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			specs := GenerateSpecsWithSeed(size.size, charDensity, 42)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				specsCopy := make([]Spec, len(specs))
				copy(specsCopy, specs)
				MakeBucketSpec2_3(specsCopy)
			}
		})
	}
}
