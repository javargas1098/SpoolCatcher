package processor


import (
"regexp"
"strings"
)


type Normalizer struct {
spaceRE *regexp.Regexp
}


func NewNormalizer() *Normalizer {
return &Normalizer{spaceRE: regexp.MustCompile(`\s+`)}
}


func (n *Normalizer) Clean(txt string) string {
// Normaliza saltos y espacios en blanco; conserva líneas
lines := strings.Split(txt, "\n")
for i, ln := range lines {
ln = strings.TrimRight(ln, " \t\r")
ln = n.spaceRE.ReplaceAllString(ln, " ")
lines[i] = ln
}
return strings.Join(lines, "\n")
}