package query

import (
	"sort"
	"strings"
)

// RankOrder returns the indices of docs ordered by descending relevance to terms,
// scored by Jaccard overlap of their lowercased word sets. Ties keep input order.
// This is the mechanical, dependency-free relevance pass; embeddings would slot in
// here behind the same interface.
func RankOrder(terms string, docs []string) []int {
	q := tokenSet(terms)
	scores := make([]float64, len(docs))
	for i, d := range docs {
		scores[i] = jaccard(q, tokenSet(d))
	}
	order := make([]int, len(docs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return scores[order[a]] > scores[order[b]] })
	return order
}

func tokenSet(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		set[w] = true
	}
	return set
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if b[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(a)+len(b)-inter)
}
