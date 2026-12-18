package build

import (
	"io/fs"

	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/foalk-inc/udone/internal/viteglob"
)

// rewriter gives the app's compiled modules what udone adds to import.meta:
// the env and glob, as Vite defines them.
type rewriter struct {
	env viteenv.Env
	app fs.FS
}

// Module rewrites code, the compiled module of the app file named name.
func (r rewriter) Module(name, code string) (string, error) {
	code, err := r.env.Module(name, code)
	if err != nil {
		return "", err
	}
	code, _, err = viteglob.Module(r.app, name, code)
	return code, err
}
