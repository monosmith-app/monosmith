package doctorfix

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monosmith-app/monosmith/packages/plugin-sdk/protocol"
)

func keepingPlan() []Planned {
	fix := protocol.Fix{Description: "use smith's standard tsconfig", Safe: true, Files: []protocol.FileEdit{
		{Path: "tsconfig.json.pre-smith", Content: "old\n"},
		{Path: "tsconfig.json", Content: "new\n"},
	}}
	return Group([]Item{{Check: "standard", Fix: &fix}})
}

func TestTheWalkAsksBeforeItDeletesTheOldFilesAFixKept(t *testing.T) {
	t.Run("yes deletes them", func(t *testing.T) {
		root := t.TempDir()
		var out bytes.Buffer
		res, err := Walk(context.Background(), keepingPlan(), Options{Root: root, Out: &out, In: strings.NewReader("y\ny\n"), Interactive: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(root, "tsconfig.json.pre-smith")); !os.IsNotExist(err) || len(res.Copies) != 0 {
			t.Fatalf("the copy is deleted: %v %+v\n%s", err, res, out.String())
		}
		if !strings.Contains(out.String(), "tsconfig.json.pre-smith") || !strings.Contains(out.String(), "Delete them?") {
			t.Fatalf("the copy is named and the question asked:\n%s", out.String())
		}
	})
	t.Run("no answer and --yes keep them", func(t *testing.T) {
		for name, o := range map[string]Options{
			"no answer": {In: strings.NewReader("y\n\n"), Interactive: true},
			"--yes":     {Yes: true},
		} {
			root := t.TempDir()
			var out bytes.Buffer
			o.Root, o.Out = root, &out
			res, err := Walk(context.Background(), keepingPlan(), o)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(root, "tsconfig.json.pre-smith")); err != nil || len(res.Copies) != 1 {
				t.Fatalf("%s: the copy stays: %v %+v", name, err, res)
			}
			if !strings.Contains(out.String(), "Do not commit them") && !strings.Contains(out.String(), "do not commit them") {
				t.Fatalf("%s: the person is told:\n%s", name, out.String())
			}
		}
	})
}

func TestDeleteCopiesRefusesAFileThatIsNotACopy(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := DeleteCopies(root, []string{"tsconfig.json"}); err == nil {
		t.Fatal("only <file>.pre-smith may be deleted")
	}
	if _, err := os.Stat(filepath.Join(root, "tsconfig.json")); err != nil {
		t.Fatal("the file stays")
	}
}
