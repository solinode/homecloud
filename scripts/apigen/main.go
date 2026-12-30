// Command apigen writes the OpenAPI description of HomeCloud's own API
// (cli/internal/apispec/openapi.json) from the route tables and the types the
// handlers read. Run it with `make api-docs`.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"log"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

const base = "github.com/homecloudhq/homecloud/cli/internal/"

type fn struct {
	decl *ast.FuncDecl
	pkg  *packages.Package
}

type route struct {
	service, method, path, action, summary string
	public                                 bool
	query                                  map[string]string // name -> type
	body                                   map[string]any
}

type gen struct{ funcs map[types.Object]fn }

var param = regexp.MustCompile(`\{([a-zA-Z_]+)(\.\.\.)?\}`)

func main() {
	dir := flag.String("dir", "../../cli", "the cli module")
	out := flag.String("out", "../../cli/internal/apispec/openapi.json", "output file")
	flag.Parse()
	pkgs, err := packages.Load(&packages.Config{Dir: *dir, Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax |
		packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps}, "./internal/...")
	if err != nil {
		log.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		os.Exit(1)
	}
	g := &gen{funcs: map[types.Object]fn{}}
	for _, p := range pkgs {
		for _, f := range p.Syntax {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
					g.funcs[p.TypesInfo.Defs[fd.Name]] = fn{fd, p}
				}
			}
		}
	}
	var routes []route
	for _, p := range pkgs {
		if !strings.HasPrefix(p.PkgPath, base) {
			continue
		}
		for _, f := range p.Syntax {
			ast.Inspect(f, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if r, ok := g.route(p, c); ok {
						routes = append(routes, r)
					}
				}
				return true
			})
		}
	}
	sort.Slice(routes, func(i, j int) bool {
		a, b := routes[i], routes[j]
		return a.path+" "+a.method < b.path+" "+b.method
	})
	b, err := document(routes)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d routes, %d with a body\n", len(routes), strings.Count(string(b), `"requestBody"`))
}

func isMethod(p *packages.Package, c *ast.CallExpr, recv, name string) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != name {
		return false
	}
	t := p.TypesInfo.TypeOf(s.X)
	return t != nil && strings.TrimPrefix(t.String(), "*") == base+recv
}

func str(p *packages.Package, e ast.Expr) (string, bool) {
	tv, ok := p.TypesInfo.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

func (g *gen) route(p *packages.Package, c *ast.CallExpr) (route, bool) {
	if !isMethod(p, c, "httpx.Router", "Handle") || len(c.Args) < 3 {
		return route{}, false
	}
	pattern, ok := str(p, c.Args[0])
	if !ok {
		log.Fatalf("%s: route pattern is not a constant", p.Fset.Position(c.Pos()))
	}
	r := route{query: map[string]string{}, service: p.PkgPath[strings.LastIndex(p.PkgPath, "/")+1:]}
	if r.service == "server" {
		r.service = "system"
	}
	r.action, _ = str(p, c.Args[1])
	r.method, r.path, ok = strings.Cut(pattern, " ")
	if !ok {
		return route{}, false // any-method proxies (/apigw/..., /lambda-url/...) are not API calls
	}
	for _, o := range c.Args[3:] {
		if oc, ok := o.(*ast.CallExpr); ok {
			if s, ok := oc.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Public" {
				r.public = true
			}
		}
	}
	switch h := ast.Unparen(c.Args[2]).(type) {
	case *ast.FuncLit:
		g.scan(p, h.Body, &r, map[types.Object]bool{})
	default:
		g.call(p, h, &r, map[types.Object]bool{})
	}
	return r, true
}

// call scans the function e refers to.
func (g *gen) call(p *packages.Package, e ast.Expr, r *route, seen map[types.Object]bool) {
	var o types.Object
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		o = p.TypesInfo.Uses[e]
	case *ast.SelectorExpr:
		o = p.TypesInfo.Uses[e.Sel]
	case *ast.CallExpr: // a wrapper: h(handler), or a function that returns the handler
		for _, a := range e.Args {
			if _, ok := p.TypesInfo.TypeOf(a).Underlying().(*types.Signature); ok {
				g.call(p, a, r, seen)
			}
		}
		g.call(p, e.Fun, r, seen)
		return
	}
	f, ok := g.funcs[o]
	if !ok || seen[o] {
		return
	}
	seen[o] = true
	if r.summary == "" && len(seen) == 1 && f.decl.Doc != nil {
		r.summary = strings.Join(strings.Fields(f.decl.Doc.Text()), " ")
	}
	g.scan(f.pkg, f.decl.Body, r, seen)
}

// scan records what a handler reads: the bound body and the query parameters.
// It follows calls that pass the request context on.
func (g *gen) scan(p *packages.Package, body ast.Node, r *route, seen map[types.Object]bool) {
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch {
		case isMethod(p, c, "httpx.Ctx", "Query"), isMethod(p, c, "httpx.Ctx", "QueryInt"):
			if name, ok := str(p, c.Args[0]); ok {
				t := "string"
				if len(c.Args) == 2 {
					t = "integer"
				}
				r.query[name] = t
			}
		case isMethod(p, c, "httpx.Ctx", "Bind"):
			t := p.TypesInfo.TypeOf(c.Args[0])
			if ptr, ok := t.(*types.Pointer); ok {
				t = ptr.Elem()
			}
			if s := schema(t, 0, map[*types.Named]bool{}); r.body == nil {
				r.body = s
			}
		default:
			for _, a := range c.Args {
				if t := p.TypesInfo.TypeOf(a); t != nil && t.String() == "*"+base+"httpx.Ctx" {
					g.call(p, c.Fun, r, seen)
					break
				}
			}
		}
		return true
	})
}

// schema is the JSON schema of the values encoding/json accepts for t.
func schema(t types.Type, depth int, open map[*types.Named]bool) map[string]any {
	if n, ok := types.Unalias(t).(*types.Named); ok {
		switch n.String() {
		case "time.Time":
			return map[string]any{"type": "string", "format": "date-time"}
		case "encoding/json.RawMessage":
			return map[string]any{"description": "any JSON value"}
		}
		if open[n] || depth > 6 {
			return map[string]any{"type": "object"}
		}
		if custom(n) {
			switch n.Obj().Name() {
			case "PolicyDocument":
				return map[string]any{"type": "object", "description": "an IAM policy document"}
			case "PlainItem":
				return map[string]any{"type": "object", "description": "an item as plain JSON: {\"id\": \"a\", \"n\": 1}"}
			}
			return map[string]any{"description": "any JSON value"}
		}
		open[n] = true
		defer delete(open, n)
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return schema(u.Elem(), depth, open)
	case *types.Basic:
		switch i := u.Info(); {
		case i&types.IsBoolean != 0:
			return map[string]any{"type": "boolean"}
		case i&types.IsInteger != 0:
			return map[string]any{"type": "integer"}
		case i&types.IsFloat != 0:
			return map[string]any{"type": "number"}
		}
		return map[string]any{"type": "string"}
	case *types.Slice:
		if b, ok := u.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Byte {
			return map[string]any{"type": "string", "format": "byte"}
		}
		return map[string]any{"type": "array", "items": schema(u.Elem(), depth+1, open)}
	case *types.Array:
		return map[string]any{"type": "array", "items": schema(u.Elem(), depth+1, open)}
	case *types.Map:
		return map[string]any{"type": "object", "additionalProperties": schema(u.Elem(), depth+1, open)}
	case *types.Struct:
		props := map[string]any{}
		fields(u, props, depth, open)
		return map[string]any{"type": "object", "properties": props}
	}
	return map[string]any{}
}

func fields(s *types.Struct, props map[string]any, depth int, open map[*types.Named]bool) {
	for i := range s.NumFields() {
		f := s.Field(i)
		name, _, _ := strings.Cut(reflect.StructTag(s.Tag(i)).Get("json"), ",")
		if name == "-" {
			continue
		}
		if f.Embedded() && name == "" {
			t := f.Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			if e, ok := t.Underlying().(*types.Struct); ok {
				fields(e, props, depth, open)
				continue
			}
		}
		if !f.Exported() {
			continue
		}
		if name == "" {
			name = f.Name()
		}
		props[name] = schema(f.Type(), depth+1, open)
	}
}

// custom reports whether n decodes itself, so its Go shape is not its JSON shape.
func custom(n *types.Named) bool {
	o, _, _ := types.LookupFieldOrMethod(types.NewPointer(n), true, n.Obj().Pkg(), "UnmarshalJSON")
	_, ok := o.(*types.Func)
	return ok
}

func document(routes []route) ([]byte, error) {
	paths := map[string]map[string]any{}
	for _, r := range routes {
		op := map[string]any{"operationId": id(r), "tags": []string{r.service},
			"responses": map[string]any{"200": map[string]any{"description": "Success"}, "default": map[string]any{"$ref": "#/components/responses/Error"}}}
		if r.summary != "" {
			op["description"] = r.summary
		}
		if r.public || r.action == "" {
			op["security"] = []any{}
		}
		if r.action != "" {
			op["summary"] = r.action
			op["x-iam-action"] = r.action
		}
		params := []any{}
		for _, m := range param.FindAllStringSubmatch(r.path, -1) {
			params = append(params, map[string]any{"name": m[1], "in": "path", "required": true, "schema": map[string]any{"type": "string"}})
		}
		names := make([]string, 0, len(r.query))
		for q := range r.query {
			names = append(names, q)
		}
		sort.Strings(names)
		for _, q := range names {
			params = append(params, map[string]any{"name": q, "in": "query", "schema": map[string]any{"type": r.query[q]}})
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if r.body != nil {
			op["requestBody"] = map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": r.body}}}
		}
		path := param.ReplaceAllString(r.path, "{$1}")
		if paths[path] == nil {
			paths[path] = map[string]any{}
		}
		paths[path][strings.ToLower(r.method)] = op
	}
	doc := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{"title": "HomeCloud API", "version": "1", "license": map[string]any{"name": "AGPL-3.0-only", "identifier": "AGPL-3.0-only"},
			"description": "HomeCloud's own JSON API, used by the console and the homecloud command. The AWS-compatible APIs are separate: point an AWS SDK at the same address for those. Generated by scripts/apigen; do not edit."},
		"servers":  []any{map[string]any{"url": "http://127.0.0.1:8080"}},
		"security": []any{map[string]any{"key": []string{}}},
		"paths":    paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{"key": map[string]any{"type": "http", "scheme": "bearer", "description": "<access key id>:<secret access key>, or a console session token"}},
			"responses": map[string]any{"Error": map[string]any{"description": "Error", "content": map[string]any{"application/json": map[string]any{"schema": map[string]any{
				"type": "object", "properties": map[string]any{"error": map[string]any{"type": "object", "properties": map[string]any{
					"code": map[string]any{"type": "string"}, "message": map[string]any{"type": "string"}}}}}}}}},
		},
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	err := e.Encode(doc)
	return b.Bytes(), err
}

// id names an operation by its method and path, which are unique; IAM actions are not.
func id(r route) string {
	var b strings.Builder
	b.WriteString(strings.ToLower(r.method))
	for _, w := range strings.FieldsFunc(strings.TrimPrefix(r.path, "/api/v1"), func(c rune) bool {
		return c == '/' || c == '-' || c == '{' || c == '}' || c == '.' || c == '_'
	}) {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}
