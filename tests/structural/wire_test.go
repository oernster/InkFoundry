package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What crosses to the page is stated twice: as Go structs and as TypeScript interfaces. The
// compiler of one never sees the other, so this compares them, field by field.

// wireFiles hold the Go half; wirePage holds the other.
var (
	wireFiles = []string{"internal/window/scene.go", "about.go"}
	wirePage  = "frontend/src/wire.ts"
	// always are the lists that are never nil. Any other list or part that can be absent is left
	// out of what is sent, since the page would read null otherwise.
	always = []string{"Scene.actions", "About.credits", "Credit.lines"}
)

var scalars = map[string]string{"string": "string", "bool": "boolean", "int": "number"}

func inTypeScript(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		if s := scalars[e.Name]; s != "" {
			return s
		}
		return e.Name
	case *ast.ArrayType:
		return inTypeScript(e.Elt) + "[]"
	case *ast.StarExpr:
		return inTypeScript(e.X)
	}
	return "unknown"
}

func syntax(t *testing.T, file string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, file), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// goShapes are the exported structs, each as its fields in TypeScript.
func goShapes(t *testing.T, file string) map[string]map[string]string {
	t.Helper()
	shapes := map[string]map[string]string{}
	ast.Inspect(syntax(t, file), func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		body, ok := spec.Type.(*ast.StructType)
		if !ok || !spec.Name.IsExported() {
			return true
		}
		fields := map[string]string{}
		for _, f := range body.Fields.List {
			tag, err := strconv.Unquote(f.Tag.Value)
			if err != nil {
				t.Fatal(err)
			}
			name, options, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
			absent := options == "omitempty"
			if absent {
				fields[name+"?"] = inTypeScript(f.Type)
			} else {
				fields[name] = inTypeScript(f.Type)
			}
			_, named := f.Type.(*ast.Ident)
			if !named && !absent && !slices.Contains(always, spec.Name.Name+"."+name) {
				t.Errorf("%s: %s.%s can be null and is sent all the same", file, spec.Name.Name, name)
			}
		}
		shapes[spec.Name.Name] = fields
		return true
	})
	return shapes
}

func TestBothSidesOfTheWireAgree(t *testing.T) {
	t.Parallel()
	ours := map[string]map[string]string{}
	for _, f := range wireFiles {
		maps.Copy(ours, goShapes(t, f))
	}
	theirs := map[string]map[string]string{}
	field := regexp.MustCompile(`(?m)^  (\w+\??): (.+)$`)
	page := strings.ReplaceAll(contents(t, filepath.Join(root, wirePage)), "\r\n", "\n")
	for _, i := range regexp.MustCompile(`(?s)export interface (\w+) \{(.*?)\n\}`).FindAllStringSubmatch(page, -1) {
		theirs[i[1]] = map[string]string{}
		for _, f := range field.FindAllStringSubmatch(i[2], -1) {
			theirs[i[1]][f[1]] = f[2]
		}
	}
	if len(ours) == 0 {
		t.Fatal("no shape was found")
	}
	for name := range ours {
		if !maps.Equal(ours[name], theirs[name]) {
			t.Errorf("%s crosses as %v; the page reads %v", name, ours[name], theirs[name])
		}
		delete(theirs, name)
	}
	for name := range theirs {
		t.Errorf("the page reads %s, which nothing sends", name)
	}
}

// methods are the exported ones of a type, whether it is held by pointer or by value.
func methods(t *testing.T, file, of string) []string {
	t.Helper()
	var names []string
	for _, d := range syntax(t, file).Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv == nil || !f.Name.IsExported() {
			continue
		}
		held := f.Recv.List[0].Type
		if star, ok := held.(*ast.StarExpr); ok {
			held = star.X
		}
		if held.(*ast.Ident).Name == of {
			names = append(names, f.Name.Name)
		}
	}
	return names
}

// TestThePageCallsWhatIsThere compares the program's exported methods with those the page calls.
func TestThePageCallsWhatIsThere(t *testing.T) {
	t.Parallel()
	// Every window offers what Page has; InkFoundry's own adds to it.
	bound := append(methods(t, "app.go", "App"), methods(t, "internal/bridge/bridge.go", "Page")...)
	text, err := os.ReadFile(filepath.Join(root, "frontend", "src", "api.ts"))
	if err != nil {
		t.Fatal(err)
	}
	program := regexp.MustCompile(`(?s)interface Program \{(.*?)\n\}`).FindSubmatch(text)
	if program == nil {
		t.Fatal("api.ts states no Program")
	}
	var called []string
	for _, m := range regexp.MustCompile(`(?m)^  (\w+)\(`).FindAllSubmatch(program[1], -1) {
		called = append(called, string(m[1]))
	}
	slices.Sort(bound)
	slices.Sort(called)
	if !slices.Equal(bound, called) {
		t.Errorf("the program offers %v; the page calls %v", bound, called)
	}
}
