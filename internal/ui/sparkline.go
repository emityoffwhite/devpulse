package ui

import "strings"

var sparkChars = []rune("▁▂▃▄▅▆▇█")

func Sparkline(values []float64) string {
	if len(values) == 0 {
		return ""
	}

	var b strings.Builder

	for _, v := range values {

		if v < 0 {
			v = 0
		}

		if v > 100 {
			v = 100
		}

		idx := int(v / 100 * float64(len(sparkChars)-1))

		b.WriteRune(sparkChars[idx])
	}

	return b.String()
}
