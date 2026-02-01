package algorithm

import (
	"strings"
	"unicode"
)

type JaccardAlgorithm struct{}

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

	set1 := make(map[string]struct{}, len(tokens1))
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

func tokenize(text string) []string {
	f := func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	}
	return strings.FieldsFunc(strings.ToLower(text), f)
}
