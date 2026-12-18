package ghpkg

import "context"

// fakeCompiler stands for the Solid compiler: it answers every file with out,
// or fails with err.
type fakeCompiler struct {
	out string
	err error
}

var _ Compiler = (*fakeCompiler)(nil)

func (f *fakeCompiler) Compile(context.Context, string, []byte) (string, error) {
	return f.out, f.err
}
