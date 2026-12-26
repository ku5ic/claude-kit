package guard

import (
	"path/filepath"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// CredentialsBelow is each credential file that a "~/" entry names and that
// exists below folder, an absolute path, as its path from there. That goes by
// the entry's own path, so a dotfiles repo a folder on it links into has none.
func CredentialsBelow(cfg *config.Config, home, folder string) []string {
	folder = FoldCase(fsx.PhysicalPath(filepath.Clean(folder)))
	var found []string
	for _, entry := range cfg.SensitivePaths {
		rest, ok := strings.CutPrefix(entry, "~/")
		if !ok {
			continue
		}
		named := filepath.Join(home, rest)
		for dir := range fsx.Up(filepath.Dir(named), "/") {
			if FoldCase(physicalTarget(dir)) == folder {
				for _, file := range credentialsAt(cfg, home, named, strings.HasSuffix(rest, "/")) {
					found = append(found, fsx.Rel(strings.TrimSuffix(dir, "/"), file))
				}
				break
			}
		}
	}
	return found
}

// credentialsAt is each credential file that exists at named, the path of a
// "~/" entry, or in it when it's a folder.
func credentialsAt(cfg *config.Config, home, named string, isDir bool) []string {
	files := []string{""}
	if isDir {
		files, _ = filesIn(physicalTarget(named))
	}
	var found []string
	for _, name := range files {
		if file := filepath.Join(named, name); fsx.IsFile(file) && IsSensitive(cfg, home, file) {
			found = append(found, file)
		}
	}
	return found
}
