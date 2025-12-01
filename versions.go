package main

import (
	"iter"
	"slices"

	"github.com/samber/lo"
	it "github.com/samber/lo/it"
)

// ============================================================================
// ОРИГИНАЛЬНАЯ ВЕРСИЯ (из main.go)
// ============================================================================

func MakeBucketSpecOriginal(specs []Spec) []Spec {
	result := make([]Spec, len(specs))
	for i, sp := range specs {
		var displayValues []string
		for _, slice := range sp.characterstics["ENTITY_ID"] {
			for _, item := range slice {
				if item.CharValue != nil {
					displayValues = append(displayValues, item.CharValue.DisplayValue)
				}
			}
		}

		for _, slice := range sp.characterstics["TEMPLATE_ID"] {
			for _, item := range slice {
				if item.Type_ == "FOO_BAR" && item.CharValue != nil {
					rule := Rule{DisplayValues: displayValues}
					sp.Rules = append(sp.Rules, rule)
				}
			}
		}
		result[i] = sp
	}
	return result
}

// ============================================================================
// ВЕРСИЯ 1А: lo.Map / lo.Filter (функциональный подход)
// ============================================================================

func MakeBucketSpec1a(specs []Spec) []Spec {
	return lo.Map(specs, func(sp Spec, _ int) Spec {
		// Собираем displayValues через lo.FlatMap
		displayValues := lo.FlatMap(sp.characterstics["ENTITY_ID"], func(slice []SpecCharValueUse, _ int) []string {
			return lo.FilterMap(slice, func(item SpecCharValueUse, _ int) (string, bool) {
				if item.CharValue != nil {
					return item.CharValue.DisplayValue, true
				}
				return "", false
			})
		})

		// Проверяем TEMPLATE_ID и создаем Rules через lo.FlatMap
		sp.Rules = lo.FlatMap(sp.characterstics["TEMPLATE_ID"], func(slice []SpecCharValueUse, _ int) []Rule {
			return lo.FilterMap(slice, func(item SpecCharValueUse, _ int) (Rule, bool) {
				if item.Type_ == "FOO_BAR" && item.CharValue != nil {
					return Rule{DisplayValues: displayValues}, true
				}
				return Rule{}, false
			})
		})
		return sp
	})
}

// ============================================================================
// ВЕРСИЯ 1Б: Итераторы + lo/it пакет
// Использует slices.Values, slices.Collect и it.FlatMap/it.FilterMap
// ============================================================================

func MakeBucketSpec1b(specs []Spec) []Spec {
	resultIter := it.Map(slices.Values(specs), func(sp Spec) Spec {
		// slices.Values для конверсии в итератор
		entityIter := slices.Values(sp.characterstics["ENTITY_ID"])

		// it.FlatMap для плоского маппинга итератора
		displayValuesIter := it.FlatMap(entityIter, func(slice []SpecCharValueUse) iter.Seq[string] {
			// it.FilterMap для фильтрации и маппинга
			return it.FilterMap(slices.Values(slice), func(item SpecCharValueUse) (string, bool) {
				if item.CharValue != nil {
					return item.CharValue.DisplayValue, true
				}
				return "", false
			})
		})

		// slices.Collect для сбора итератора в слайс
		displayValues := slices.Collect(displayValuesIter)

		// Обрабатываем TEMPLATE_ID через итераторы
		templateIter := slices.Values(sp.characterstics["TEMPLATE_ID"])
		rulesIter := it.FlatMap(templateIter, func(slice []SpecCharValueUse) iter.Seq[Rule] {
			return it.FilterMap(slices.Values(slice), func(item SpecCharValueUse) (Rule, bool) {
				if item.Type_ == "FOO_BAR" && item.CharValue != nil {
					return Rule{DisplayValues: displayValues}, true
				}
				return Rule{}, false
			})
		})
		sp.Rules = slices.Collect(rulesIter)
		return sp
	})
	return slices.Collect(resultIter)
}

// ============================================================================
// ВЕРСИЯ 2: Хелпер методы для Spec
// ============================================================================

// GetSpecCharValueUsesByCharId возвращает плоский слайс SpecCharValueUse по charId (через for)
func (s Spec) GetSpecCharValueUsesByCharId(charId string) []SpecCharValueUse {
	var result []SpecCharValueUse
	if values, exists := s.characterstics[charId]; exists {
		for _, slice := range values {
			result = append(result, slice...)
		}
	}
	return result
}

// GetSpecCharValueUsesByCharId1a возвращает плоский слайс через lo.Flatten
func (s Spec) GetSpecCharValueUsesByCharId1a(charId string) []SpecCharValueUse {
	if values, exists := s.characterstics[charId]; exists {
		return lo.Flatten(values)
	}
	return []SpecCharValueUse{}
}

// GetSpecCharValueUsesByCharId1b возвращает итератор через it.FlatMap
func (s Spec) GetSpecCharValueUsesByCharId1b(charId string) iter.Seq[SpecCharValueUse] {
	if values, exists := s.characterstics[charId]; exists {
		return it.FlatMap(slices.Values(values), func(slice []SpecCharValueUse) iter.Seq[SpecCharValueUse] {
			return slices.Values(slice)
		})
	}
	return it.Empty[SpecCharValueUse]()
}

// refsToStrings конвертирует []*Ref в []string (через for)
func refsToStrings(refs []*Ref) []string {
	result := make([]string, len(refs))
	for i, ref := range refs {
		result[i] = ref.DisplayValue
	}
	return result
}

// refsToStrings1a конвертирует []*Ref в []string через lo.Map
func refsToStrings1a(refs []*Ref) []string {
	return lo.Map(refs, func(ref *Ref, _ int) string {
		return ref.DisplayValue
	})
}

// refsToStrings1b конвертирует []*Ref в []string через итераторы
func refsToStrings1b(refs []*Ref) []string {
	iter := it.Map(slices.Values(refs), func(ref *Ref) string {
		return ref.DisplayValue
	})
	return slices.Collect(iter)
}

// GetCharValuesByCharId возвращает только ненулевые CharValue по charId (через for)
func (s Spec) GetCharValuesByCharId(charId string) []*Ref {
	var result []*Ref
	for _, item := range s.GetSpecCharValueUsesByCharId(charId) {
		if item.CharValue != nil {
			result = append(result, item.CharValue)
		}
	}
	return result
}

// GetCharValuesByCharId1a возвращает только ненулевые CharValue через lo.FilterMap
func (s Spec) GetCharValuesByCharId1a(charId string) []*Ref {
	return lo.FilterMap(
		s.GetSpecCharValueUsesByCharId1a(charId),
		func(item SpecCharValueUse, _ int) (*Ref, bool) {
			if item.CharValue != nil {
				return item.CharValue, true
			}
			return nil, false
		},
	)
}

// GetCharValuesByCharId1b возвращает только ненулевые CharValue через итераторы
func (s Spec) GetCharValuesByCharId1b(charId string) []*Ref {
	iter := it.FilterMap(
		s.GetSpecCharValueUsesByCharId1b(charId),
		func(item SpecCharValueUse) (*Ref, bool) {
			if item.CharValue != nil {
				return item.CharValue, true
			}
			return nil, false
		},
	)
	return slices.Collect(iter)
}

func MakeBucketSpec2(specs []Spec) []Spec {
	result := make([]Spec, len(specs))
	for i, sp := range specs {
		charValues := sp.GetCharValuesByCharId("ENTITY_ID")

		for _, item := range sp.GetSpecCharValueUsesByCharId("TEMPLATE_ID") {
			if item.Type_ == "FOO_BAR" && item.CharValue != nil {
				rule := Rule{DisplayValues: refsToStrings(charValues)}
				sp.Rules = append(sp.Rules, rule)
			}
		}
		result[i] = sp
	}
	return result
}

// ============================================================================
// ВЕРСИЯ 3: Иммутабельный метод GetRules()
// ============================================================================

// GetRules возвращает новые Rules для Spec (иммутабельный подход через for)
func (s Spec) GetRules() []Rule {
	var rules []Rule
	charValues := s.GetCharValuesByCharId("ENTITY_ID")

	for _, item := range s.GetSpecCharValueUsesByCharId("TEMPLATE_ID") {
		if item.Type_ == "FOO_BAR" && item.CharValue != nil {
			rule := Rule{DisplayValues: refsToStrings(charValues)}
			rules = append(rules, rule)
		}
	}
	return rules
}

func MakeBucketSpec3(specs []Spec) []Spec {
	result := make([]Spec, len(specs))
	for i, sp := range specs {
		sp.Rules = sp.GetRules()
		result[i] = sp
	}
	return result
}
