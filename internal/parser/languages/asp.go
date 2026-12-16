package languages

import (
	"regexp"
	"strings"

	"github.com/zzet/gortex/internal/graph"
	"github.com/zzet/gortex/internal/parser"
)

// ASPExtractor indexes Classic ASP pages and application lifecycle scripts.
// An SSI target may be a fragment of any language, so don't claim .inc globally.
type ASPExtractor struct{}

func NewASPExtractor() *ASPExtractor       { return &ASPExtractor{} }
func (*ASPExtractor) Language() string     { return "asp" }
func (*ASPExtractor) Extensions() []string { return []string{".asp", ".asa"} }

// Match directives and code in source order so an include inside a VB string
// does not become a dependency. The captures are inline code, server script
// attributes and body, the SSI form (file or virtual), and the two quoting
// styles for SSI paths.
var aspBlock = regexp.MustCompile(`(?is)<%(.*?)%>` +
	`|<script\b([^>]*\srunat\s*=\s*(?:"server"|'server'|server\b)[^>]*)>(.*?)</script\s*>` +
	`|<!--\s*#include\s+(file|virtual)\s*=\s*(?:"([^"]+)"|'([^']+)')\s*-->`)
var aspOtherScript = regexp.MustCompile(`(?i)\blanguage\s*=\s*["']?(?:javascript|jscript)\b`)

// VBScript declares a property per accessor: Property Get, Let or Set Name.
// The VB.NET extractor reads the word after Property as the name, so blank the
// accessor keyword; spaces keep every column and line.
var aspPropertyAccessor = regexp.MustCompile(`(?im)^([ \t]*(?:(?:Public|Private)[ \t]+(?:Default[ \t]+)?)?Property[ \t]+)(Get|Let|Set)[ \t]`)

func (e *ASPExtractor) Extract(filePath string, src []byte) (*parser.ExtractionResult, error) {
	// VBScript shares VB's keyword-delimited declarations. Blank markup instead
	// of joining blocks: declarations can span blocks and need original lines.
	code := make([]byte, len(src))
	for i, c := range src {
		code[i] = ' '
		if c == '\n' {
			code[i] = c
		}
	}
	var imports []*graph.Edge
	for _, m := range aspBlock.FindAllSubmatchIndex(src, -1) {
		switch {
		case m[2] >= 0:
			copy(code[m[2]:m[3]], src[m[2]:m[3]])
		case m[4] >= 0:
			if !aspOtherScript.Match(src[m[4]:m[5]]) {
				copy(code[m[6]:m[7]], src[m[6]:m[7]])
			}
		default:
			start, end := m[10], m[11]
			if start < 0 {
				start, end = m[12], m[13]
			}
			// The resolver needs the form: file= is relative to the page,
			// virtual= to the site root when it starts with a slash.
			form := strings.ToLower(string(src[m[8]:m[9]]))
			imports = append(imports, &graph.Edge{From: filePath, To: "unresolved::import::" + string(src[start:end]), Kind: graph.EdgeImports, FilePath: filePath, Line: lineAt(src, m[0]),
				Meta: map[string]any{graph.ASPIncludeMeta: form}})
		}
	}
	for _, m := range aspPropertyAccessor.FindAllSubmatchIndex(code, -1) {
		for i := m[4]; i < m[5]; i++ {
			code[i] = ' '
		}
	}
	result, err := NewVBNetExtractor().Extract(filePath, code)
	if err != nil {
		return nil, err
	}
	for _, node := range result.Nodes {
		node.Language = e.Language()
	}
	result.Edges = append(result.Edges, imports...)
	return result, nil
}
