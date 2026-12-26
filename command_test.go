package command_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	command "github.com/gloo-foo/cmd-ls"
)

// run returns the names and the errors of a source.
func run(t *testing.T, source gloo.Source[[]byte]) ([]string, []error) {
	t.Helper()
	var names []string
	var errs []error
	for item := range source.Stream(t.Context()).Chan() {
		if item.Error != nil {
			errs = append(errs, item.Error)
			continue
		}
		names = append(names, string(item.Value))
	}
	return names, errs
}

// tree returns a filesystem in memory.
func tree(t *testing.T) afero.Fs {
	t.Helper()
	memory := afero.NewMemMapFs()
	for _, file := range []string{"/r/b/z", "/r/b/.k/y", "/r/a", "/r/B", "/r/b.x", "/r/.h/v", "/r/.i"} {
		if err := afero.WriteFile(memory, file, []byte("text"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	return memory
}

func TestLs(t *testing.T) {
	memory := command.LsFs{Fs: tree(t)}
	recursive, all := command.LsRecursive, command.LsAll
	for _, tt := range []struct {
		name    string
		path    gloo.File
		options []command.Option
		want    []string
	}{
		{name: "L1 names", path: "/r", want: []string{"B", "a", "b", "b.x"}},
		{name: "L1 a path with a separator", path: "/r/", want: []string{"B", "a", "b", "b.x"}},
		{name: "L1 a file", path: "/r/a", want: []string{"/r/a"}},
		{name: "L1 a hidden file", path: "/r/.i", want: []string{"/r/.i"}},
		{name: "L2 all", path: "/r", options: []command.Option{all}, want: []string{".h", ".i", "B", "a", "b", "b.x"}},
		{name: "L2 a hidden directory", path: "/r/.h", want: []string{"v"}},
		{name: "L3 recursive", path: "/r", options: []command.Option{recursive}, want: []string{"B", "a", "b", "b/z", "b.x"}},
		{name: "L3 a path with a separator", path: "/r/", options: []command.Option{recursive}, want: []string{"B", "a", "b", "b/z", "b.x"}},
		{name: "L3 a hidden directory", path: "/r/.h", options: []command.Option{recursive}, want: []string{"v"}},
		{name: "L3 all", path: "/r", options: []command.Option{recursive, all}, want: []string{".h", ".h/v", ".i", "B", "a", "b", "b/.k", "b/.k/y", "b/z", "b.x"}},
		{name: "L4 long", path: "/r/b", options: []command.Option{command.LsLongFormat}, want: []string{"-rw-r----- 4 z"}},
		{name: "L4 a long file", path: "/r/a", options: []command.Option{command.LsLongFormat}, want: []string{"-rw-r----- 4 /r/a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := command.Ls(tt.path, append(tt.options, memory)...)
			for range 2 { // a source can run again
				if got, errs := run(t, source); !slices.Equal(got, tt.want) || errs != nil {
					t.Errorf("got %q, %v, want %q", got, errs, tt.want)
				}
			}
		})
	}
}

func TestLs_OperatingSystem(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := errors.Join(
		os.Mkdir("d", 0o700), os.WriteFile(filepath.Join("d", ".f"), nil, 0o600), os.Symlink("d", "link"),
		os.Symlink("../none", filepath.Join("d", "x")),
	); err != nil {
		t.Fatal(err)
	}
	options := []command.Option{command.LsRecursive, command.LsAll}
	for _, tt := range []struct {
		name string
		path gloo.File
		want []string
	}{
		{name: "L3 the current directory", path: ".", want: []string{"d", "d/.f", "d/x", "link"}},
		{name: "L5 a link", path: "link", want: []string{".f", "x"}},
		{name: "L5 a broken link", path: "d/x", want: []string{"d/x"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, errs := run(t, command.Ls(tt.path, options...)); !slices.Equal(got, tt.want) || errs != nil {
				t.Errorf("got %q, %v, want %q", got, errs, tt.want)
			}
		})
	}
}

// lockedFs fails to open one path.
type lockedFs struct {
	afero.Fs
	path string
}

func (l lockedFs) Open(name string) (afero.File, error) {
	if name == l.path {
		return nil, fs.ErrPermission
	}
	return l.Fs.Open(name)
}

func TestLs_Errors(t *testing.T) {
	got, errs := run(t, command.Ls("/r", command.LsFs{Fs: lockedFs{Fs: tree(t), path: "/r/b"}}, command.LsRecursive))
	if want := []string{"B", "a", "b", "b.x"}; !slices.Equal(got, want) {
		t.Errorf("L6: got %q, want %q", got, want)
	}
	if len(errs) != 1 || !errors.Is(errs[0], fs.ErrPermission) {
		t.Errorf("L6: got %v, want one fs.ErrPermission", errs)
	}
	if got, errs = run(t, command.Ls("/none", command.LsFs{Fs: tree(t)})); got != nil || len(errs) != 1 ||
		!errors.Is(errs[0], fs.ErrNotExist) {
		t.Errorf("got %q, %v, want one fs.ErrNotExist", got, errs)
	}
}
