package main

import "strings"

func GenerateArt(s string, banner map[rune][]string) string {
	if s == "" {
		return ""
	}

	segment := SplitInput(s)

	if len(segment) == 2 && segment[0] == "" && segment[1] == "" {
		return "\n"
	}

	var result strings.Builder
	for i, seg := range segment {
		if seg == "" {
			if len(segment) == 2 && i == 0 {
				result.WriteString("\n")
				continue
			}

			if i == len(segment)-1 {
				for j := 0; j < 8; j++ {
					result.WriteString("\n")
				}
				continue
			}
			result.WriteString("\n")
			continue
		}
		row := RenderLine(seg, banner)
		for _, r := range row {
			result.WriteString(r + "\n")
		}
	}
	return result.String()
}
