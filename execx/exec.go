package execx

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync"

	"berquerant/install-via-git-go/errorx"
	"berquerant/install-via-git-go/filepathx"
	"berquerant/install-via-git-go/logx"
)

//go:generate go tool goconfig -field "Dir filepathx.DirPath|Env Env" -option -output exec_config_generated.go

// Executor is a shell command executor.
type Executor interface {
	Execute(ctx context.Context, opt ...ConfigOption) (Result, error)
}

func NewExecutorFromStrings(scripts []string, shell ...string) Executor {
	if len(scripts) == 0 {
		return NewNoopExecutor()
	}
	return NewRawScript(
		"set -ex\n"+strings.Join(scripts, "\n"),
		shell...,
	)
}

func NewNoopExecutor() *NoopExecutor {
	return &NoopExecutor{}
}

type NoopExecutor struct{}

func (*NoopExecutor) Execute(_ context.Context, _ ...ConfigOption) (Result, error) {
	return Result{}, nil
}

func NewCommand(args ...string) *Command {
	return &Command{
		args: args,
	}
}

type Command struct {
	args []string
}

type Result struct {
	Args   []string
	Stderr string
	Stdout string
}

type cmd struct {
	args []string
	dir  string
	env  Env
}

func (c *Command) Execute(ctx context.Context, opt ...ConfigOption) (Result, error) {
	config := NewConfigBuilder().Dir(filepathx.PWD()).Env(NewEnv()).Build()
	config.Apply(opt...)

	env := EnvFromEnviron()
	env.Merge(config.Env.Get())

	return run(ctx, &cmd{
		args: c.args,
		dir:  config.Dir.Get().String(),
		env:  env,
	})
}

func scanStream(w io.Writer, r io.Reader, consumer func(string)) error {
	br := bufio.NewReader(io.TeeReader(r, w))
	for {
		buf, err := br.ReadBytes('\n')
		if len(buf) > 0 {
			if buf[len(buf)-1] == '\n' {
				buf = buf[:len(buf)-1]
			}
			consumer(string(buf))
		}
		if err == nil {
			continue
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
}

func run(ctx context.Context, c *cmd) (result Result, retErr error) {
	logx.Info("exec start",
		logx.S("dir", c.dir),
		logx.SS("args", c.args),
	)
	logx.Debug("exec start",
		logx.SS("env", c.env.IntoSlice()),
	)
	defer func() {
		logx.Info("exec end", logx.Err(retErr))
	}()

	args := c.env.ExpandStrings(c.args)
	execCmd := exec.CommandContext(ctx, args[0], args[1:]...)
	execCmd.Dir = c.dir
	execCmd.Env = c.env.IntoSlice()

	stdoutPipe, err := execCmd.StdoutPipe()
	if err != nil {
		retErr = errorx.Errorf(err, "exec stdout pipe")
		return
	}
	stderrPipe, err := execCmd.StderrPipe()
	if err != nil {
		retErr = errorx.Errorf(err, "exec stderr pipe")
		return
	}

	if err := execCmd.Start(); err != nil {
		retErr = errorx.Errorf(err, "exec command start")
		return
	}

	var (
		stdoutBuf     bytes.Buffer
		stderrBuf     bytes.Buffer
		stdoutReadErr error
		stderrReadErr error
		wg            sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		stdoutReadErr = scanStream(&stdoutBuf, stdoutPipe, logx.Raw)
	}()
	go func() {
		defer wg.Done()
		stderrReadErr = scanStream(&stderrBuf, stderrPipe, logx.Raw)
	}()
	wg.Wait()

	if readErr := errors.Join(stdoutReadErr, stderrReadErr); readErr != nil {
		retErr = errorx.Errorf(readErr, "exec read wait")
		return
	}
	if err := execCmd.Wait(); err != nil {
		retErr = errorx.Errorf(err, "exec command")
		return
	}

	result.Args = args
	result.Stdout = stdoutBuf.String()
	result.Stderr = stderrBuf.String()
	return
}
