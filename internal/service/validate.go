package service

import "strings"

func trim(s string) string { return strings.TrimSpace(s) }

func validateLen1to200(s string) bool {
	n := len(s)
	return n >= 1 && n <= 200
}
