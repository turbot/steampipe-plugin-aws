package threatmodel

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repoRoot is the repository root, two folders above this package.
const repoRoot = "../.."

var (
	codeSpan   = regexp.MustCompile("`([^`\n]+)`")
	lineSuffix = regexp.MustCompile(`:\d+$`)
)

// missingPaths returns every repo path that doc names in a code span and that
// does not exist under root. A span counts as a path when it starts with a
// top-level folder of the repo (aws/, internal/, scripts/, .github/) or is a
// bare *.yml file name, which is looked up in .github/workflows/ and then in
// the repo root. A trailing :line is ignored.
func missingPaths(doc, root string) []string {
	var missing []string
	seen := map[string]bool{}
	for _, m := range codeSpan.FindAllStringSubmatch(doc, -1) {
		span := lineSuffix.ReplaceAllString(m[1], "")
		if strings.ContainsAny(span, " *{}()") || seen[span] {
			continue
		}
		var paths []string
		switch {
		case strings.HasPrefix(span, "aws/"), strings.HasPrefix(span, "internal/"),
			strings.HasPrefix(span, "scripts/"), strings.HasPrefix(span, ".github/"):
			paths = []string{span}
		case strings.HasSuffix(span, ".yml") && !strings.Contains(span, "/"):
			paths = []string{filepath.Join(".github", "workflows", span), span}
		default:
			continue
		}
		seen[span] = true
		found := false
		for _, path := range paths {
			if _, err := os.Stat(filepath.Join(root, path)); err == nil {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, span)
		}
	}
	return missing
}

// THREAT-MODEL.md must exist, keep its three parts, and name only files that
// are still in the repo, so a rename or removal cannot leave it pointing at
// controls that moved.
func TestThreatModelExistsAndNamesRealFiles(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot, "THREAT-MODEL.md"))
	if err != nil {
		t.Fatalf("THREAT-MODEL.md is missing from the repo root: %v", err)
	}
	doc := string(data)

	for _, heading := range []string{"## Assets", "## Who reaches the code", "## Boundaries and controls"} {
		if !strings.Contains(doc, heading) {
			t.Errorf("THREAT-MODEL.md has no %q section", heading)
		}
	}

	if missing := missingPaths(doc, repoRoot); len(missing) > 0 {
		t.Errorf("THREAT-MODEL.md names paths that do not exist: %v", missing)
	}
}

// A path that is not in the repo must be reported, and one that is must not.
// The repo is built in a temporary folder so the test owns its inputs.
func TestMissingPathsReportsStalePaths(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"aws/service.go", ".github/workflows/test-pr.yml", ".goreleaser.yml"} {
		full := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	doc := "Real: `aws/service.go`, `aws/service.go:120`, `test-pr.yml`, `.goreleaser.yml`. " +
		"Gone: `aws/no_such_file.go`, `no-such-workflow.yml`, `internal/gone/`. Not a path: `foo`."
	got := missingPaths(doc, root)
	want := []string{"aws/no_such_file.go", "no-such-workflow.yml", "internal/gone/"}
	if len(got) != len(want) {
		t.Fatalf("missingPaths = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("missingPaths[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
