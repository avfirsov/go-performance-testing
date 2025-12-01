package main

import (
	"testing"
)

// Пустой тест для активации бенчмарков
func TestDummy(t *testing.T) {}

// ============================================================================
// ТЕСТЫ КОРРЕКТНОСТИ
// ============================================================================

// TestCorrectness проверяет, что все версии дают одинаковый результат
func TestCorrectness(t *testing.T) {
	specs := GenerateSpecsWithSeed(100, charDensity, 42)

	// Эталонный результат (Original возвращает новый слайс)
	specsCopyForOriginal := deepCopySpecs(specs)
	original := MakeBucketSpecOriginal(specsCopyForOriginal)

	// Проверяем все версии
	versions := []struct {
		name string
		fn   func([]Spec) []Spec
	}{
		{"1a", MakeBucketSpec1a},
		{"1b", MakeBucketSpec1b},
		{"2", MakeBucketSpec2},
		{"3", MakeBucketSpec3},
		{"1a+2+3", MakeBucketSpec1a2_3},
		{"1b+2+3", MakeBucketSpec1b2_3},
		{"1a+3", MakeBucketSpec1a_3},
		{"1b+3", MakeBucketSpec1b_3},
		{"1a+2", MakeBucketSpec1a_2},
		{"1b+2", MakeBucketSpec1b_2},
		{"2+3", MakeBucketSpec2_3},
	}

	for _, v := range versions {
		t.Run(v.name, func(t *testing.T) {
			result := v.fn(deepCopySpecs(specs))

			if !specsEqual(original, result) {
				t.Errorf("Версия %s даёт отличающийся результат от Original", v.name)

				// Детальная диагностика
				if len(original) != len(result) {
					t.Errorf("  Разная длина: Original=%d, %s=%d", len(original), v.name, len(result))
				} else {
					for i := range original {
						if !rulesEqual(original[i].Rules, result[i].Rules) {
							t.Errorf("  Spec[%d].Rules отличаются", i)
							t.Errorf("    Original: %+v", original[i].Rules)
							t.Errorf("    %s: %+v", v.name, result[i].Rules)
							break
						}
					}
				}
			}
		})
	}
}

// deepCopySpecs создаёт глубокую копию слайса Spec
// Копирует не только слайс, но и вложенные структуры
func deepCopySpecs(specs []Spec) []Spec {
	result := make([]Spec, len(specs))
	for i, spec := range specs {
		// Копируем characteristics
		newChars := make(Characterstics)
		for key, slices := range spec.characterstics {
			newSlices := make([][]SpecCharValueUse, len(slices))
			for j, slice := range slices {
				newSlice := make([]SpecCharValueUse, len(slice))
				copy(newSlice, slice)
				newSlices[j] = newSlice
			}
			newChars[key] = newSlices
		}

		result[i] = Spec{
			characterstics: newChars,
			Rules:          []Rule{}, // Rules будут заполнены функцией
		}
	}
	return result
}

// specsEqual сравнивает два слайса Spec с учётом того, что nil и [] эквивалентны
func specsEqual(a, b []Spec) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !rulesEqual(a[i].Rules, b[i].Rules) {
			return false
		}
	}
	return true
}

// rulesEqual сравнивает два слайса Rules с учётом того, что nil и [] эквивалентны
func rulesEqual(a, b []Rule) bool {
	// Нормализуем: nil и [] считаем эквивалентными
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !stringSlicesEqual(a[i].DisplayValues, b[i].DisplayValues) {
			return false
		}
	}
	return true
}

// stringSlicesEqual сравнивает два слайса строк с учётом того, что nil и [] эквивалентны
func stringSlicesEqual(a, b []string) bool {
	// Нормализуем: nil и [] считаем эквивалентными
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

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
