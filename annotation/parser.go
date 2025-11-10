package annotation

import (
	"regexp"
	"strings"
)

var reAnnotation = regexp.MustCompile(`@([A-Za-z_][A-Za-z0-9_]*)\(([^)]*)\)`)

func ParseLine(line string) []Annotation {
	matches := reAnnotation.FindAllStringSubmatch(line, -1)
	var results []Annotation
	for _, m := range matches {
		args := parseArgs(m[2])
		results = append(results, Annotation{
			Name: m[1],
			Args: args,
		})
	}
	return results
}

func parseArgs(argstr string) map[string]any {
	args := map[string]any{}
	if argstr == "" {
		return args
	}
	parts := strings.Split(argstr, ",")
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) == 2 {
			key := strings.TrimSpace(kv[0])
			val := strings.Trim(strings.TrimSpace(kv[1]), `"`)
			args[key] = val
		}
	}
	return args
}
