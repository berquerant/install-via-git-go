package execx

import (
	"context"
	"os"

	"berquerant/install-via-git-go/errorx"
	"berquerant/install-via-git-go/filepathx"
	"berquerant/install-via-git-go/logx"
)

func NewRawScript(content string, shell ...string) *RawScript {
	return &RawScript{
		content: content,
		shell:   shell,
	}
}

type RawScript struct {
	content string
	shell   []string
}

func (s *RawScript) Execute(ctx context.Context, opt ...ConfigOption) (Result, error) {
	config := NewConfigBuilder().Dir(filepathx.PWD()).Env(NewEnv()).Build()
	config.Apply(opt...)

	env := EnvFromEnviron()
	env.Merge(config.Env.Get())

	scriptPath, err := writeScriptFile(env.Expand(s.content))
	if err != nil {
		return Result{}, errorx.Errorf(err, "prepare script file")
	}
	defer func() {
		_ = os.Remove(scriptPath)
	}()

	logx.Debug("exec script")
	logx.DebugRaw(s.content)

	args := append(append([]string{}, s.shell...), scriptPath)
	return run(ctx, &cmd{
		args: args,
		dir:  config.Dir.Get().String(),
		env:  env,
	})
}

func writeScriptFile(content string) (string, error) {
	f, err := os.CreateTemp("", "ivg-script-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	if err := os.Chmod(name, 0755); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}
