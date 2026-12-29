package execx

import "berquerant/install-via-git-go/filepathx"

type config struct {
	dir filepathx.DirPath
	env Env
}

func newConfig(opt ...ConfigOption) config {
	c := config{
		dir: filepathx.PWD(),
		env: NewEnv(),
	}
	for _, f := range opt {
		f(&c)
	}
	return c
}

type ConfigOption func(*config)

func WithDir(v filepathx.DirPath) ConfigOption {
	return func(c *config) {
		c.dir = v
	}
}

func WithEnv(v Env) ConfigOption {
	return func(c *config) {
		c.env = v
	}
}
