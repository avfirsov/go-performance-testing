package main

type Ref struct {
	DisplayValue string
}

type SpecCharValueUse struct {
	CharValue *Ref
	Type_     string
}

type Characterstics = map[string][][]SpecCharValueUse

type Rule struct {
	DisplayValues []string
}

type Spec struct {
	characterstics Characterstics
	Rules          []Rule
}

func MakeBucketSpec(specs []Spec) {
	for _, sp := range specs {

		var displayValues []string
		for _, i := range sp.characterstics["ENTITY_ID"] {
			for _, ii := range i {
				if ii.CharValue != nil {
					displayValues = append(displayValues, ii.CharValue.DisplayValue)
				}
			}
		}

		for _, i := range sp.characterstics["TEMPLATE_ID"] {
			for _, ii := range i {
				if ii.Type_ == "FOO_BAR" && ii.CharValue != nil {
					rule := Rule{DisplayValues: displayValues}
					sp.Rules = append(sp.Rules, rule)
				}
			}
		}
	}
}
