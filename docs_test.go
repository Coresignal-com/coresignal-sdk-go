package coresignal

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func packageFiles(t *testing.T) map[string]*ast.File {
	t.Helper()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	set := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = file
	}
	if len(files) == 0 {
		t.Fatal("found no Go files")
	}
	return files
}

func startsWithName(doc *ast.CommentGroup, name string) bool {
	return doc != nil && strings.HasPrefix(doc.Text(), name+" ")
}

func exportedReceiver(function *ast.FuncDecl) bool {
	if function.Recv == nil {
		return true
	}
	receiver := function.Recv.List[0].Type
	if star, pointer := receiver.(*ast.StarExpr); pointer {
		receiver = star.X
	}
	switch generic := receiver.(type) {
	case *ast.IndexExpr:
		receiver = generic.X
	case *ast.IndexListExpr:
		receiver = generic.X
	}
	name, named := receiver.(*ast.Ident)
	return named && name.IsExported()
}

func declarationDoc(decl *ast.GenDecl, own *ast.CommentGroup) *ast.CommentGroup {
	if own == nil && !decl.Lparen.IsValid() {
		return decl.Doc
	}
	return own
}

func TestEveryExportedNameHasADocCommentThatStartsWithIt(t *testing.T) {
	for name, file := range packageFiles(t) {
		if !startsWithName(file.Doc, "Package") && file.Doc != nil {
			t.Errorf("%s: the package comment does not start with Package", name)
		}
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Name.IsExported() && exportedReceiver(decl) && !startsWithName(decl.Doc, decl.Name.Name) {
					t.Errorf("%s: %s has no doc comment that starts with its name", name, decl.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						if spec.Name.IsExported() && !startsWithName(declarationDoc(decl, spec.Doc), spec.Name.Name) {
							t.Errorf("%s: %s has no doc comment that starts with its name", name, spec.Name.Name)
						}
					case *ast.ValueSpec:
						for _, value := range spec.Names {
							grouped := ast.IsGenerated(file) && decl.Lparen.IsValid() && decl.Doc != nil
							if value.IsExported() && !grouped &&
								!startsWithName(declarationDoc(decl, spec.Doc), value.Name) {
								t.Errorf("%s: %s has no doc comment that starts with its name", name, value.Name)
							}
						}
					}
				}
			}
		}
	}
}

func TestEveryFieldOfAHandWrittenTypeHasADocCommentThatStartsWithIt(t *testing.T) {
	for name, file := range packageFiles(t) {
		if ast.IsGenerated(file) {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			spec, isType := node.(*ast.TypeSpec)
			if !isType || !spec.Name.IsExported() {
				return true
			}
			fields, isStruct := spec.Type.(*ast.StructType)
			if !isStruct {
				return true
			}
			for _, field := range fields.Fields.List {
				for _, fieldName := range field.Names {
					if fieldName.IsExported() && !startsWithName(field.Doc, fieldName.Name) {
						t.Errorf("%s: %s.%s has no doc comment that starts with its name", name, spec.Name.Name,
							fieldName.Name)
					}
				}
			}
			return true
		})
	}
}

func TestThePackageHasOneDocComment(t *testing.T) {
	documented := []string{}
	for name, file := range packageFiles(t) {
		if file.Doc != nil {
			documented = append(documented, name)
		}
	}
	if len(documented) != 1 || documented[0] != "doc.go" {
		t.Fatalf("the package comment is in %v, want only doc.go", documented)
	}
}
