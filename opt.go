package command

import (
	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"
)

// Option is one setting of [Ls]. The options are [LsAll], [LsRecursive],
// [LsLongFormat] and [LsFs].
type Option = gloo.Option[Settings]

// LsFs is the filesystem of the directory. Default: the one of the operating system.
type LsFs struct{ afero.Fs }

type lsAllFlag bool

const (
	// LsAll selects the hidden names too (-a).
	LsAll lsAllFlag = true
	// LsNoAll is the default: no hidden names.
	LsNoAll lsAllFlag = false
)

type lsRecursiveFlag bool

const (
	// LsRecursive adds the entries of each directory (-R).
	LsRecursive lsRecursiveFlag = true
	// LsNoRecursive is the default: only the names in the directory itself.
	LsNoRecursive lsRecursiveFlag = false
)

type lsLongFormatFlag bool

const (
	// LsLongFormat puts the mode and the size before each name (-l).
	LsLongFormat lsLongFormatFlag = true
	// LsNoLongFormat is the default: only the names.
	LsNoLongFormat lsLongFormatFlag = false
)

// Settings is what the options of one [Ls] call select.
type Settings struct {
	fs           afero.Fs
	isAll        lsAllFlag
	isRecursive  lsRecursiveFlag
	isLongFormat lsLongFormatFlag
}

// Configure sets the filesystem.
func (v LsFs) Configure(s Settings) Settings { s.fs = v.Fs; return s }

// Configure selects whether the hidden names are a part of the output.
func (v lsAllFlag) Configure(s Settings) Settings { s.isAll = v; return s }

// Configure selects whether the entries of each directory are a part of the output.
func (v lsRecursiveFlag) Configure(s Settings) Settings { s.isRecursive = v; return s }

// Configure selects whether the mode and the size are a part of the output.
func (v lsLongFormatFlag) Configure(s Settings) Settings { s.isLongFormat = v; return s }
