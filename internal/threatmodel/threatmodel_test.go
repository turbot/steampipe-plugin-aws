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

var codeSpan = regexp.MustCompile("`([^`\n]+)`")

// missingPaths returns every repo path that doc names in a code span and that
// does not exist under root. A span counts as a path when it starts with a
// top-level folder of the repo (aws/, internal/, scripts/, .github/) or is a
// workflow file name (*.yml), which is looked up in .github/workflows/.
func missingPaths(doc, root string) []string {
	var missing []string
	seen := map[string]bool{}
	for _, m := range codeSpan.FindAllStringSubmatch(doc, -1) {
		span := m[1]
		if strings.ContainsAny(span, " *{}()") || seen[span] {
			continue
		}
		var path string
		switch {
		case strings.HasPrefix(span, "aws/"), strings.HasPrefix(span, "internal/"),
			strings.HasPrefix(span, "scripts/"), strings.HasPrefix(span, ".github/"):
			path = span
		case strings.HasSuffix(span, ".yml") && !strings.Contains(span, "/"):
			path = filepath.Join(".github", "workflows", span)
		default:
			continue
		}
		seen[span] = true
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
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
func TestMissingPathsReportsStalePaths(t *testing.T) {
	doc := "Real: `aws/service.go` and `test-pr.yml`. Gone: `aws/no_such_file.go`, `no-such-workflow.yml`, `internal/gone/`. Not a path: `foo`."
	got := missingPaths(doc, repoRoot)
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
