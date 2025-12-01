package main

import (
	"fmt"
	"math/rand"
)

// GenerateSpecs создает синтетические данные для тестирования
// size - количество Spec элементов
// charDensity - процент заполнения characteristics (0.0 - 1.0)
func GenerateSpecs(size int, charDensity float64) []Spec {
	specs := make([]Spec, size)

	for i := 0; i < size; i++ {
		specs[i] = generateSingleSpec(charDensity)
	}

	return specs
}

func generateSingleSpec(charDensity float64) Spec {
	spec := Spec{
		characterstics: make(Characterstics),
		Rules:          []Rule{},
	}

	// Генерируем ENTITY_ID (50-80% заполнение)
	if rand.Float64() < charDensity {
		entityCount := rand.Intn(5) + 3 // 3-7 элементов
		entitySlices := make([][]SpecCharValueUse, entityCount)

		for j := 0; j < entityCount; j++ {
			innerCount := rand.Intn(3) + 2 // 2-4 элемента
			innerSlice := make([]SpecCharValueUse, innerCount)

			for k := 0; k < innerCount; k++ {
				// 80% вероятность что CharValue не nil
				var charValue *Ref
				if rand.Float64() < 0.8 {
					charValue = &Ref{
						DisplayValue: fmt.Sprintf("ENTITY_%d_%d_%d", j, k, rand.Intn(1000)),
					}
				}

				innerSlice[k] = SpecCharValueUse{
					CharValue: charValue,
					Type_:     "ENTITY_TYPE",
				}
			}

			entitySlices[j] = innerSlice
		}

		spec.characterstics["ENTITY_ID"] = entitySlices
	}

	// Генерируем TEMPLATE_ID (50-80% заполнение)
	if rand.Float64() < charDensity {
		templateCount := rand.Intn(4) + 2 // 2-5 элементов
		templateSlices := make([][]SpecCharValueUse, templateCount)

		for j := 0; j < templateCount; j++ {
			innerCount := rand.Intn(3) + 1 // 1-3 элемента
			innerSlice := make([]SpecCharValueUse, innerCount)

			for k := 0; k < innerCount; k++ {
				// 70% вероятность что CharValue не nil
				var charValue *Ref
				if rand.Float64() < 0.7 {
					charValue = &Ref{
						DisplayValue: fmt.Sprintf("TEMPLATE_%d_%d_%d", j, k, rand.Intn(1000)),
					}
				}

				// 30% вероятность что Type_ == "FOO_BAR"
				typeValue := "OTHER_TYPE"
				if rand.Float64() < 0.3 {
					typeValue = "FOO_BAR"
				}

				innerSlice[k] = SpecCharValueUse{
					CharValue: charValue,
					Type_:     typeValue,
				}
			}

			templateSlices[j] = innerSlice
		}

		spec.characterstics["TEMPLATE_ID"] = templateSlices
	}

	return spec
}

// GenerateSpecsWithSeed создает детерминированные данные для бенчмарков
func GenerateSpecsWithSeed(size int, charDensity float64, seed int64) []Spec {
	rand.Seed(seed)
	return GenerateSpecs(size, charDensity)
}
