package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalConfig(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"HOME": root, "GTOK_CONFIG_DIR": filepath.Join(root, "config"), "PATH": os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null"}
	repo := filepath.Join(root, "repo")
	writeFixture(t, filepath.Join(repo, "README"), "x\n")
	trustGit(t, repo, "init", "-q")
	if HasConfig(repo, env) {
		t.Fatal("no config expected")
	}
	path, err := Init(ScopeLocal, repo, env)
	if err != nil || filepath.Base(path) != LocalName {
		t.Fatalf("init: %s %v", path, err)
	}
	exclude, err := ExcludeLocal(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ExcludeLocal(repo); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(exclude); strings.Count(string(data), "/"+LocalName+"\n") != 1 {
		t.Fatalf("exclude: %q", data)
	}
	if out := trustGit(t, repo, "status", "--porcelain"); strings.Contains(out, LocalName) {
		t.Fatalf("local config not excluded: %s", out)
	}
	// Outside user trust, local policy applies but its hooks do not run.
	writeFixture(t, filepath.Join(repo, LocalName), "version: 1\npolicy: {mode: enforce}\nhooks: {pre: [{id: mine, command: [./mine]}]}\n")
	c, notes, err := LoadEffective("", repo, env)
	if err != nil || len(c.Hooks) != 0 || c.Policy.Mode != ModeEnforce || !HasConfig(repo, env) || !strings.Contains(strings.Join(notes, "\n"), "local hooks, transforms and delegates") {
		t.Fatalf("untrusted local: %+v %v %v", c, notes, err)
	}
	// A user-trusted repository runs local hooks, which come last.
	writeFixture(t, filepath.Join(root, "config", "config.yaml"), "version: 1\ntrust: {repositories: ["+repo+"]}\n")
	c, notes, err = LoadEffective("", repo, env)
	if err != nil || len(c.Hooks) != 1 || c.Hooks[0].ID != "mine" || c.Policy.Mode != ModeEnforce {
		t.Fatalf("local only: %+v %v %v", c, notes, err)
	}
	// With .gtok.yaml: project hooks need trust, local hooks follow them.
	writeFixture(t, filepath.Join(repo, ".gtok.yaml"), "version: 1\nhooks: {pre: [{id: team, command: [./team]}]}\n")
	if _, _, _, _, err := TrustProject("", repo, env, false, true); err != nil {
		t.Fatal(err)
	}
	c, notes, err = LoadEffective("", repo, env)
	if err != nil || len(c.Hooks) != 2 || c.Hooks[0].ID != "team" || c.Hooks[1].ID != "mine" {
		t.Fatalf("order: %+v %v %v", c.Hooks, notes, err)
	}
	// trust and files are .gtok.yaml-only.
	writeFixture(t, filepath.Join(repo, LocalName), "version: 1\ntrust: {include: [x]}\n")
	if _, notes, _ = LoadEffective("", repo, env); !strings.Contains(strings.Join(notes, "\n"), "local config ignored") {
		t.Fatalf("trust in local: %v", notes)
	}
}
