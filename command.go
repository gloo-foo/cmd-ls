// Package command provides ls, which outputs the names in a directory.
package command

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/spf13/afero"
)

// Ls is a source of the names in the directory path, one name in a line.
//
//   - L1: The names are in byte order. If path is not a directory, the output is path.
//   - L2: A name that starts with "." is hidden. LsAll (-a) selects the hidden names.
//     The names "." and ".." are not a part of the output.
//   - L3: LsRecursive (-R) adds the entries of each directory after the directory, as
//     paths below path. It does not go into a hidden directory without LsAll.
//   - L4: LsLongFormat (-l) puts the mode and the size before each name, with a space
//     after each of them.
//   - L5: If path is a symbolic link to a directory, ls lists that directory.
//     LsRecursive does not go through another link.
//   - L6: A directory that ls cannot read does not stop the run. Its error comes after
//     the last name.
func Ls(path gloo.File, options ...Option) gloo.Source[[]byte] {
	return source{path: path, settings: gloo.Configure(Settings{fs: afero.NewOsFs()}, options...)}
}

// source is the stream of one [Ls] call. It is a value, so it can run again.
type source struct {
	path     gloo.File
	settings Settings
}

// Stream starts the names.
func (s source) Stream(ctx context.Context) gloo.Stream[[]byte] {
	walk := gloo.Walk{Fs: s.settings.fs, Root: s.path, Descend: s.settings.isListed, IsRootFollowed: true}
	return gloo.From(ctx, walk, patterns.FilterMap(func(entry gloo.Entry) ([]byte, bool, error) {
		return s.line(entry), s.settings.selects(entry), nil
	}))
}

// isListed reports whether the entries of a directory are a part of the output.
func (s Settings) isListed(entry gloo.Entry) bool {
	return entry.Depth == 0 || bool(s.isRecursive) && s.selects(entry)
}

// selects reports whether the entry is a part of the output.
func (s Settings) selects(entry gloo.Entry) bool {
	if entry.Depth == 0 {
		return !entry.Info.IsDir()
	}
	return bool(s.isAll) || !strings.HasPrefix(entry.Info.Name(), ".")
}

// line returns the output for the entry.
func (s source) line(entry gloo.Entry) []byte {
	name := s.name(entry)
	if !s.settings.isLongFormat {
		return []byte(name)
	}
	return fmt.Appendf(nil, "%s %d %s", entry.Info.Mode(), entry.Info.Size(), name)
}

// name returns the path of the entry below s.path, or s.path itself.
func (s source) name(entry gloo.Entry) string {
	if entry.Depth == 0 {
		return string(s.path)
	}
	below := strings.TrimPrefix(string(entry.Path), string(s.path))
	return strings.TrimPrefix(below, string(filepath.Separator))
}
