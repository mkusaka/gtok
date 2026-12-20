package install

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const gitVersionFile = "git-version.json"

type gitVersionRecord struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTimeNs"`
	Version string `json:"version"`
}

// RecordGitVersion remembers real Git's version for this exact executable, so
// the wrapper need not run `git --version` on every invocation. Stat follows
// symlinks: an upgrade behind /opt/homebrew/bin/git invalidates the record.
func RecordGitVersion(stateDir, real, version string) error {
	info, err := os.Stat(real)
	if err != nil {
		return err
	}
	data, err := json.Marshal(gitVersionRecord{Path: real, Size: info.Size(), ModTime: info.ModTime().UnixNano(), Version: version})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(stateDir, gitVersionFile+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(stateDir, gitVersionFile))
}

// CachedGitVersion returns the recorded version while real is unchanged.
func CachedGitVersion(stateDir, real string) (string, bool) {
	data, err := os.ReadFile(filepath.Join(stateDir, gitVersionFile))
	if err != nil {
		return "", false
	}
	var r gitVersionRecord
	if json.Unmarshal(data, &r) != nil || r.Path != real || r.Version == "" {
		return "", false
	}
	info, err := os.Stat(real)
	if err != nil || info.Size() != r.Size || info.ModTime().UnixNano() != r.ModTime {
		return "", false
	}
	return r.Version, true
}
