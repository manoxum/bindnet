package native

import "strings"

// Expand resolve ${VAR}, ${VAR:-omissão} (que pode ter outras dentro) e $$, como o compose.
func Expand(text string, env map[string]string) string {
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '$' || i+1 == len(text) {
			out.WriteByte(text[i])
			continue
		}
		if text[i+1] == '$' {
			out.WriteByte('$')
			i++
			continue
		}
		if text[i+1] != '{' {
			out.WriteByte('$')
			continue
		}
		depth, end := 0, i+1
		for ; end < len(text); end++ {
			if text[end] == '{' {
				depth++
			} else if text[end] == '}' {
				if depth--; depth == 0 {
					break
				}
			}
		}
		name, fallback, _ := strings.Cut(text[i+2:end], ":-")
		if value := env[name]; value != "" {
			out.WriteString(value)
		} else {
			out.WriteString(Expand(fallback, env))
		}
		i = end
	}
	return out.String()
}
