package main

import (
	"iter"
	"slices"

	"github.com/samber/lo"
	it "github.com/samber/lo/it"
)

// ============================================================================
// КОМБИНИРОВАННЫЕ ВЕРСИИ
// ============================================================================

// Комбинация 1а+2+3
func MakeBucketSpec1a2_3(specs []Spec) []Spec {
	// Используем lo.Map для применения GetRules1a к каждому Spec
	return lo.Map(specs, func(s Spec, _ int) Spec {
		s.Rules = s.GetRules1a()
		return s
	})
}

func (s Spec) GetRules1a() []Rule {
	// Шаг 1: Получаем charValues через хелпер 1а
	charValues := s.GetCharValuesByCharId1a("ENTITY_ID")

	// Шаг 2: Получаем все SpecCharValueUse для TEMPLATE_ID через хелпер 1а
	templateItems := s.GetSpecCharValueUsesByCharId1a("TEMPLATE_ID")

	// Шаг 3: Фильтруем и создаем Rules через lo.FilterMap
	return lo.FilterMap(
		templateItems,
		func(item SpecCharValueUse, _ int) (Rule, bool) {
			if item.Type_ == "FOO_BAR" && item.CharValue != nil {
				return Rule{DisplayValues: refsToStrings1a(charValues)}, true
			}
			return Rule{}, false
		},
	)
}

// Комбинация 1б+2+3
func MakeBucketSpec1b2_3(specs []Spec) []Spec {
	// Используем итераторы для применения GetRules1b к каждому Spec
	resultIter := it.Map(slices.Values(specs), func(s Spec) Spec {
		s.Rules = s.GetRules1b()
		return s
	})
	return slices.Collect(resultIter)
}

func (s Spec) GetRules1b() []Rule {
	// Шаг 1: Получаем charValues через хелпер 1б
	charValues := s.GetCharValuesByCharId1b("ENTITY_ID")

	// Шаг 2: Получаем итератор SpecCharValueUse для TEMPLATE_ID через хелпер 1б
	templateIter := s.GetSpecCharValueUsesByCharId1b("TEMPLATE_ID")

	// Шаг 3: Фильтруем и создаем Rules через it.FilterMap
	rulesIter := it.FilterMap(templateIter, func(item SpecCharValueUse) (Rule, bool) {
		if item.Type_ == "FOO_BAR" && item.CharValue != nil {
			return Rule{DisplayValues: refsToStrings1b(charValues)}, true
		}
		return Rule{}, false
	})

	// Шаг 4: Собираем итератор в слайс
	return slices.Collect(rulesIter)
}

// Комбинация 1а+3
func MakeBucketSpec1a_3(specs []Spec) []Spec {
	// Используем lo.Map для применения GetRules1aOnly к каждому Spec
	return lo.Map(specs, func(s Spec, _ int) Spec {
		s.Rules = s.GetRules1aOnly()
		return s
	})
}

func (s Spec) GetRules1aOnly() []Rule {
	// Версия 1а для обеих частей: ТОЛЬКО lo методы
	displayValues := lo.FlatMap(s.characterstics["ENTITY_ID"], func(slice []SpecCharValueUse, _ int) []string {
		return lo.FilterMap(slice, func(item SpecCharValueUse, _ int) (string, bool) {
			if item.CharValue != nil {
				return item.CharValue.DisplayValue, true
			}
			return "", false
		})
	})

	// ТОЛЬКО lo методы для создания Rules
	return lo.FlatMap(s.characterstics["TEMPLATE_ID"], func(slice []SpecCharValueUse, _ int) []Rule {
		return lo.FilterMap(slice, func(item SpecCharValueUse, _ int) (Rule, bool) {
			if item.Type_ == "FOO_BAR" && item.CharValue != nil {
				return Rule{DisplayValues: displayValues}, true
			}
			return Rule{}, false
		})
	})
}

// Комбинация 1б+3
func MakeBucketSpec1b_3(specs []Spec) []Spec {
	// Используем итераторы для применения GetRules1bOnly к каждому Spec
	resultIter := it.Map(slices.Values(specs), func(s Spec) Spec {
		s.Rules = s.GetRules1bOnly()
		return s
	})
	return slices.Collect(resultIter)
}

func (s Spec) GetRules1bOnly() []Rule {
	// Версия 1б для обеих частей: ТОЛЬКО итераторы
	entityIter := slices.Values(s.characterstics["ENTITY_ID"])
	displayValuesIter := it.FlatMap(entityIter, func(slice []SpecCharValueUse) iter.Seq[string] {
		return it.FilterMap(slices.Values(slice), func(item SpecCharValueUse) (string, bool) {
			if item.CharValue != nil {
				return item.CharValue.DisplayValue, true
			}
			return "", false
		})
	})
	displayValues := slices.Collect(displayValuesIter)

	// ТОЛЬКО итераторы для создания Rules
	templateIter := slices.Values(s.characterstics["TEMPLATE_ID"])
	rulesIter := it.FlatMap(templateIter, func(slice []SpecCharValueUse) iter.Seq[Rule] {
		return it.FilterMap(slices.Values(slice), func(item SpecCharValueUse) (Rule, bool) {
			if item.Type_ == "FOO_BAR" && item.CharValue != nil {
				return Rule{DisplayValues: displayValues}, true
			}
			return Rule{}, false
		})
	})

	return slices.Collect(rulesIter)
}

// Комбинация 1а+2
func MakeBucketSpec1a_2(specs []Spec) []Spec {
	// Используем lo.Map для обработки каждого Spec
	return lo.Map(specs, func(sp Spec, _ int) Spec {
		// Версия 1а для displayValues: ТОЛЬКО lo
		displayValues := lo.FlatMap(sp.characterstics["ENTITY_ID"], func(slice []SpecCharValueUse, _ int) []string {
			return lo.FilterMap(slice, func(item SpecCharValueUse, _ int) (string, bool) {
				if item.CharValue != nil {
					return item.CharValue.DisplayValue, true
				}
				return "", false
			})
		})

		// Версия 2: хелпер метод + ТОЛЬКО lo для создания Rules
		sp.Rules = lo.FilterMap(
			sp.GetSpecCharValueUsesByCharId("TEMPLATE_ID"),
			func(item SpecCharValueUse, _ int) (Rule, bool) {
				if item.Type_ == "FOO_BAR" && item.CharValue != nil {
					return Rule{DisplayValues: displayValues}, true
				}
				return Rule{}, false
			},
		)
		return sp
	})
}

// Комбинация 1б+2
func MakeBucketSpec1b_2(specs []Spec) []Spec {
	// Используем итераторы для обработки каждого Spec
	resultIter := it.Map(slices.Values(specs), func(sp Spec) Spec {
		// Версия 1б для displayValues: ТОЛЬКО итераторы
		entityIter := slices.Values(sp.characterstics["ENTITY_ID"])
		displayValuesIter := it.FlatMap(entityIter, func(slice []SpecCharValueUse) iter.Seq[string] {
			return it.FilterMap(slices.Values(slice), func(item SpecCharValueUse) (string, bool) {
				if item.CharValue != nil {
					return item.CharValue.DisplayValue, true
				}
				return "", false
			})
		})
		displayValues := slices.Collect(displayValuesIter)

		// Версия 2: хелпер метод + ТОЛЬКО итераторы для создания Rules
		templateIter := slices.Values(sp.GetSpecCharValueUsesByCharId("TEMPLATE_ID"))
		rulesIter := it.FilterMap(templateIter, func(item SpecCharValueUse) (Rule, bool) {
			if item.Type_ == "FOO_BAR" && item.CharValue != nil {
				return Rule{DisplayValues: displayValues}, true
			}
			return Rule{}, false
		})
		sp.Rules = slices.Collect(rulesIter)
		return sp
	})
	return slices.Collect(resultIter)
}

// Комбинация 2+3
func MakeBucketSpec2_3(specs []Spec) []Spec {
	// Это уже реализовано в MakeBucketSpec3, так как версия 3 использует методы из версии 2
	return MakeBucketSpec3(specs)
}
