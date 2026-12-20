//go:build unix

package cli

import (
	"testing"

	"github.com/mkusaka/gtok/internal/config"
	"github.com/mkusaka/gtok/internal/model"
	"github.com/mkusaka/gtok/internal/policy"
)

// Target-constrained rules must still resolve the commands they can act on;
// unrelated reads skip the resolver's subprocesses.
func TestResolutionCouldMatter(t *testing.T) {
	repo := config.StringList{"/repo", "/repo/worktrees/*"}
	c := &config.Config{Policy: config.Policy{Rules: []config.Rule{
		{ID: "no-force-push", Decision: "deny", Match: config.Match{RepoRoots: repo, Operations: config.StringList{"remote.push.*"}, Parameters: map[string]string{"forceMode": "unconditional"}}},
		{ID: "no-stash", Decision: "deny", Match: config.Match{RepoRoots: repo, Operations: config.StringList{"stash.push", "stash.pop"}}},
		{ID: "no-write-in-primary", Decision: "audit", Match: config.Match{Operations: config.StringList{"history.commit.*"}, Worktrees: config.StringList{"/repo"}}},
	}}, Hooks: config.HookList{{ID: "merge-once", Phase: config.PhasePre, Match: config.Match{Operations: config.StringList{"history.merge.start"}}}}}
	c.ApplyDefaults()
	for _, tc := range []struct {
		argv []string
		want bool
	}{
		{[]string{"rev-parse", "HEAD"}, false},
		{[]string{"status", "--short"}, false},
		{[]string{"log", "--oneline", "-1"}, false},
		{[]string{"push", "--force", "origin", "x"}, true},
		{[]string{"push", "origin", "x"}, true},
		{[]string{"stash"}, true},
		{[]string{"commit", "-m", "x"}, true},
		{[]string{"merge", "origin/main"}, true},
		{[]string{"pull"}, true}, // pending parameters.mode can make the op unknown
	} {
		result := normalizeInvocation(c, model.Invocation{Argv: tc.argv})
		if got := resolutionCouldMatter(c, policy.Subject{Result: result, Argv: result.Source.Argv}); got != tc.want {
			t.Errorf("%v: got %t, want %t (ops %+v)", tc.argv, got, tc.want, result.Operations)
		}
	}
	if resolutionCouldMatter(&config.Config{}, policy.Subject{Result: normalizeInvocation(c, model.Invocation{Argv: []string{"push"}})}) {
		t.Error("nothing configured still resolved")
	}
}
