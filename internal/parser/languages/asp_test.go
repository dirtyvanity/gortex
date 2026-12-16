package languages

import (
	"testing"

	"github.com/zzet/gortex/internal/graph"
	"github.com/zzet/gortex/internal/parser"
)

func TestClassicASP(t *testing.T) {
	reg := parser.NewRegistry()
	RegisterAll(reg)
	for _, ext := range []string{".asp", ".asa"} {
		t.Run(ext, func(t *testing.T) {
			e, ok := reg.GetByExtension(ext)
			if !ok || e.Language() != "asp" {
				t.Fatalf("missing Classic ASP extractor for %s", ext)
			}
			path := "global" + ext
			empty, err := e.Extract(path, nil)
			if err != nil || len(empty.Nodes) != 1 || empty.Nodes[0].Kind != graph.KindFile {
				t.Fatalf("empty file: %+v, %v", empty, err)
			}
			src := []byte(`<script>
function BrowserOnly() {}
</script>
<!--#include file="lib/db.inc"-->
<% Function Load(id)
 sql = "SELECT * FROM users"
 ' Sub Comment()
End Function %>
<!-- #INCLUDE virtual='/shared/menu.asp' -->
<script language="VBScript" runat=server>
Class Cart
 Public Sub Reset()
 End Sub
End Class
</script>`)
			result, err := e.Extract(path, src)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]int{path: 1, path + "::Load": 5, path + "::Cart": 11, path + "::Cart.Reset": 12}
			for _, n := range result.Nodes {
				if n.Language != "asp" || want[n.ID] != n.StartLine {
					t.Errorf("unexpected node %+v", n)
				}
				delete(want, n.ID)
			}
			if len(want) > 0 {
				t.Errorf("missing nodes %v", want)
			}
			imports := map[string]int{"unresolved::import::lib/db.inc": 4, "unresolved::import::/shared/menu.asp": 9}
			forms := map[string]string{"unresolved::import::lib/db.inc": "file", "unresolved::import::/shared/menu.asp": "virtual"}
			for _, edge := range result.Edges {
				if edge.Kind == graph.EdgeImports {
					if edge.From != path || imports[edge.To] != edge.Line || edge.Meta[graph.ASPIncludeMeta] != forms[edge.To] {
						t.Errorf("unexpected import %+v", edge)
					}
					delete(imports, edge.To)
				}
			}
			if len(imports) > 0 {
				t.Errorf("missing imports %v", imports)
			}
		})
	}
}

func TestClassicASPPropertyAccessors(t *testing.T) {
	src := []byte(`<%
Class Cart
 Private mTotal
 Public Property Get Total()
  Total = mTotal
 End Property
 Public Property Let Total(v)
  mTotal = v
 End Property
 Property Set Owner(o)
 End Property
 Public Default Property Get Item(i)
 End Property
End Class
%>`)
	result, err := NewASPExtractor().Extract("cart.asp", src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*graph.Node{}
	for _, n := range result.Nodes {
		got[n.ID] = n
	}
	want := map[string][2]int{"cart.asp::Cart.Total": {4, 9}, "cart.asp::Cart.Owner": {10, 11}, "cart.asp::Cart.Item": {12, 13}}
	for id, span := range want {
		n := got[id]
		if n == nil || n.Kind != graph.KindField || n.StartLine != span[0] || n.EndLine != span[1] {
			t.Errorf("%s: got %+v, want field at lines %v", id, n, span)
		}
	}
	// Property Get and Let Total are one property: one node, one member_of.
	if len(got) != 5 {
		t.Errorf("want the file, Cart and 3 properties, got %v", got)
	}
	members := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == graph.EdgeMemberOf {
			members[edge.From]++
		}
	}
	for id := range want {
		if members[id] != 1 {
			t.Errorf("%s has %d member_of edges, want 1", id, members[id])
		}
	}
	for _, id := range []string{"cart.asp::Cart.Get", "cart.asp::Cart.Let", "cart.asp::Cart.Set"} {
		if got[id] != nil {
			t.Errorf("accessor keyword indexed as %s", id)
		}
	}
}
