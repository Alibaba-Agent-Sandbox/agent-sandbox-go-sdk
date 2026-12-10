//go:build ignore

// Extract declared Go parameter identifiers and exported struct fields for the cross-SDK contract test.
package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func receiver(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return receiver(x.X)
	case *ast.IndexExpr:
		return receiver(x.X)
	}
	return ""
}

func main() {
	api := struct{ Functions, Fields map[string][]string }{map[string][]string{}, map[string][]string{}}
	paths, err := filepath.Glob("*.go")
	if err != nil {
		panic(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			panic(err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				name := d.Name.Name
				if d.Recv != nil {
					owner := receiver(d.Recv.List[0].Type)
					if owner == "pageContinuation" {
						owner = "page"
					}
					if owner == "fileContent" {
						owner = "FileContent"
					}
					name = owner + "." + name
				}
				names := []string{}
				for _, f := range d.Type.Params.List {
					for _, n := range f.Names {
						names = append(names, n.Name)
					}
				}
				api.Functions[name] = names
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					t, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					s, ok := t.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, f := range s.Fields.List {
						for _, n := range f.Names {
							if n.IsExported() {
								api.Fields[t.Name.Name] = append(api.Fields[t.Name.Name], n.Name)
							}
						}
					}
				}
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(&api); err != nil {
		panic(err)
	}
}
