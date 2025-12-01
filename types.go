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
