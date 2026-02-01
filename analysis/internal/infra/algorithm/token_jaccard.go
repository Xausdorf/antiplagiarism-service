package algorithm

import (
	"strings"
	"unicode"
)

type JaccardAlgorithm struct{}

type JaccardData struct {
	tokens   []string
	tokenSet map[string]struct{}
}

func NewJaccardAlgorithm() *JaccardAlgorithm {
	return &JaccardAlgorithm{}
}

func (j *JaccardAlgorithm) Compare(text1, text2 string) float64 {
	tokens1 := tokenize(text1)
	tokens2 := tokenize(text2)

	if len(tokens1) == 0 && len(tokens2) == 0 {
		return 1.0
	}
	if len(tokens1) == 0 || len(tokens2) == 0 {
		return 0.0
	}

	set1 := make(map[string]struct{})
	for _, t := range tokens1 {
		set1[t] = struct{}{}
	}

	intersection := 0
	union := len(set1)

	for _, t := range tokens2 {
		if _, exists := set1[t]; exists {
			intersection++
		} else {
			union++
		}
	}

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func (j *JaccardAlgorithm) Precompute(text string) any {
	tokens := tokenize(text)
	set := make(map[string]struct{})
	for _, t := range tokens {
		set[t] = struct{}{}
	}
	return &JaccardData{
		tokens:   tokens,
		tokenSet: set,
	}
}

func (j *JaccardAlgorithm) ComparePrecomputed(v1, v2 any) float64 {
	d1, ok1 := v1.(*JaccardData)
	d2, ok2 := v2.(*JaccardData)

	if !ok1 || !ok2 {
		return 0.0
	}

	if len(d1.tokens) == 0 && len(d2.tokens) == 0 {
		return 1.0
	}
	if len(d1.tokens) == 0 || len(d2.tokens) == 0 {
		return 0.0
	}

	set1 := d1.tokenSet
	tokens2 := d2.tokens

	intersection := 0
	union := len(set1)

	for _, t := range tokens2 {
		if _, exists := set1[t]; exists {
			intersection++
		} else {
			union++
		}
	}

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func tokenize(text string) []string {
	f := func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	}
	return strings.FieldsFunc(strings.ToLower(text), f)
}
