package config

import (
	"strconv"
)

type Matrix struct {
	MinScore   float32
	SelectHits int
}

func loadMatrix(e *env) Matrix {
	minScore, _ := strconv.ParseFloat(e.required("MIN_SCORE"), 32)

	cfg := Matrix{
		MinScore:   float32(minScore),
		SelectHits: e.intRange("SELECT_HITS", 3, 1, 5),
	}

	return cfg
}
