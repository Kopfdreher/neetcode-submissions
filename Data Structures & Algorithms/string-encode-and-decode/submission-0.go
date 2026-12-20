import (
	"strconv"
	"strings"
)

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var b strings.Builder
	for _, t := range strs {
		b.WriteString(strconv.Itoa(len(t)) + "#" + t)
	}
	return b.String()
}

func (s *Solution) Decode(enc string) []string {
	var out []string
	for i := 0; i < len(enc); {
		j := strings.IndexByte(enc[i:], '#') + i
		n, _ := strconv.Atoi(enc[i:j])
		out = append(out, enc[j+1:j+1+n])
		i = j + 1 + n
	}
	return out
}
