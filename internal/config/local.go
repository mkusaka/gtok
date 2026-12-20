package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// LocalName is the personal, uncommitted project config (like CLAUDE.local.md).
const LocalName = ".gtok.local.yaml"

// localPath returns the repository-root .gtok.local.yaml when it exists.
func localPath(cwd, home string) (string, error) {
	root, err := projectRoot(cwd, home)
	if root == "" || err != nil {
		return "", err
	}
	p := filepath.Join(root, LocalName)
	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return p, nil
}

// LocalPath is where the local config for cwd lives (it may not exist yet).
func LocalPath(cwd string, env map[string]string) (string, error) {
	project, err := ProjectPath(cwd, env)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(project), LocalName), nil
}

// mergeLocal layers .gtok.local.yaml after the project config. Its executables
// run only in a repository covered by user trust; the same restrictions as a
// project config apply otherwise (no runtime/logging, policy can only tighten).
func mergeLocal(c *Config, notes []string, cwd string, env map[string]string) (*Config, []string, error) {
	ignore := func(path string, err error) (*Config, []string, error) {
		message := "local config ignored: " + err.Error()
		c.Diagnostics = append(c.Diagnostics, message)
		notes = append(notes, message)
		if env["GTOK_FAIL_CLOSED"] == "1" {
			return c, notes, err
		}
		return c, notes, nil
	}
	local, err := localPath(cwd, env["HOME"])
	if err != nil {
		return ignore(local, err)
	}
	if local == "" {
		return c, notes, nil
	}
	warnWritable(local, &notes)
	data, _, err := readProjectData(local, c.Runtime.FileMaxBytes)
	if err != nil {
		return ignore(local, err)
	}
	p, n, err := parseProject(data, local)
	if err != nil {
		return ignore(local, err)
	}
	if field(n, "trust") != nil {
		return ignore(local, fmt.Errorf("%s: trust is only meaningful in .gtok.yaml", local))
	}
	for _, h := range p.trustHooks() {
		if h.Files != nil {
			return ignore(local, fmt.Errorf("%s: hook %s: files is only meaningful in .gtok.yaml (local hooks run without trust)", local, h.ID))
		}
	}
	notes = append(notes, projectUnknownKeys(n, local)...)
	// Like a clone's .gtok.yaml, local executables need a user-trusted repository;
	// declarative policy still applies (it can only tighten).
	executables := "hooks run under user trust"
	if len(p.trustHooks()) != 0 {
		if key, entry := TrustMatch(c.Trust, filepath.Dir(local), env); entry == "" {
			p.Hooks, p.Transforms, p.Delegates = nil, nil, nil
			executables = "hooks ignored: repository not in user trust.repositories/directories"
			notes = append(notes, fmt.Sprintf("local hooks, transforms and delegates in %s ignored; add the repository to user trust.repositories", local))
		} else {
			executables = fmt.Sprintf("hooks run under user trust.%s %q", key, entry)
		}
	}
	merged := *c
	if err := mergeProject(&merged, p, n, local, cwd, env, &notes); err != nil {
		return ignore(local, err)
	}
	notes = append(notes, fmt.Sprintf("Local config: %s (loaded; %s)", local, executables))
	return &merged, notes, nil
}
