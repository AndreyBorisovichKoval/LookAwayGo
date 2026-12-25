package core

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Check the literal calls in the application, including tray and dialog code.
func TestLanguageDictionaries(t *testing.T) {
	keys := map[string]bool{}
	format := regexp.MustCompile("%[0-9]*[sdx]")
	files := token.NewFileSet()
	err := filepath.WalkDir("..", func(path string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				if fun.Name != "tr" {
					return true
				}
			case *ast.SelectorExpr:
				if fun.Sel.Name != "Tr" {
					return true
				}
			default:
				return true
			}
			key, ok := call.Args[1].(*ast.BasicLit)
			if !ok {
				return true
			}
			en, _ := strconv.Unquote(key.Value)
			keys[en] = true
			tg := tajik[en]
			if strings.TrimSpace(tg) == "" || strings.Join(format.FindAllString(en, -1), "") != strings.Join(format.FindAllString(tg, -1), "") || strings.Count(en, "|") != strings.Count(tg, "|") {
				t.Errorf("%s missing or mismatched translation for %q", files.Position(key.Pos()), en)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) < 300 {
		t.Fatalf("unexpectedly few messages: %d", len(keys))
	}
	if len(Languages) != 16 || len(localeCodes)+3 != len(Languages) {
		t.Fatal("language menu")
	}
	for i, code := range localeCodes {
		s := Defaults()
		s.SetLanguage(i + 3)
		dict := dictionaries[i]()
		for key := range tajik {
			v := dict[key]
			if strings.TrimSpace(v) == "" || strings.Join(format.FindAllString(key, -1), "") != strings.Join(format.FindAllString(v, -1), "") || strings.Count(key, "|") != strings.Count(v, "|") || strings.Count(key, "\n") != strings.Count(v, "\n") || s.Tr("", key) != v {
				t.Errorf("%s missing or mismatched translation for %q: %q", code, key, v)
			}
		}
	}
	t.Logf("%d literal messages, %d dictionary entries checked per language", len(keys), len(tajik))
}
func TestLocalesAndSceneSettings(t *testing.T) {
	var old Settings
	if err := json.Unmarshal([]byte(`{"version":2,"english":true}`), &old); err != nil || old.Language() != 1 || old.BreakView(Far) != SceneWithText || old.BreakView(Walk) != SceneWithText || old.LoopScenes {
		t.Fatal(old, err)
	}
	for i := range Languages {
		s := Defaults()
		s.SetLanguage(i)
		s.FarView, s.WalkView, s.LoopScenes = SceneOnly, TextOnly, true
		for _, p := range []Settings{s.ProfileCopy(), s.Shared(), s.Preset(1)} {
			data, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			var copy Settings
			if err = json.Unmarshal(data, &copy); err != nil || copy.Validate() != nil || copy.Language() != i || copy.BreakView(Far) != SceneOnly || copy.BreakView(Walk) != TextOnly || !copy.LoopScenes {
				t.Fatal(err, copy)
			}
		}
	}
	s := Defaults()
	s.Tajik = true
	if s.Label(Walk) != "Қадамзанӣ" || s.Label(Far) != "Нигоҳ ба дур" || len(s.Prompts(Blink)) == 0 {
		t.Fatal("missing labels")
	}
	s.EN = true
	if s.Validate() == nil {
		t.Fatal("ambiguous language")
	}
	s.EN = false
	s.FarView = -1
	if s.Validate() == nil {
		t.Fatal("invalid mode")
	}
	s.FarView, s.WalkView = 0, 3
	if s.Validate() == nil {
		t.Fatal("invalid mode")
	}
}
