// Package oshost is the driven adapter over the operating system: the file
// system, the process environment, child processes, signals, the network, the
// clock and the user identity. The axis cores and leaves declare the subset they
// consume as their own port, and System satisfies each of them; no other package
// of the library calls os, os/exec, os/signal, syscall or runtime.
package oshost

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// System launches child processes on the given standard streams.
type System struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// New returns the operating-system adapter over the given standard streams.
func New(stdin io.Reader, stdout, stderr io.Writer) System {
	return System{stdin: stdin, stdout: stdout, stderr: stderr}
}

// IsTerminal reports whether both the input and the output of System are a
// terminal, so a person is there to answer a question.
func (s System) IsTerminal() bool { return isTerminal(s.stdin) && isTerminal(s.stdout) }

// ReadLine reads one line from the input of System without its line ending. It
// reads a byte at a time, so it consumes nothing beyond the line. Input that
// ends before a line ending returns what it read, or io.EOF if it read nothing.
func (s System) ReadLine() (string, error) {
	if s.stdin == nil {
		return "", io.EOF
	}
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := s.stdin.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				return strings.TrimSuffix(string(line), "\r"), nil
			}
			line = append(line, buf[0])
		}
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) > 0 {
				return string(line), nil
			}
			return "", err
		}
	}
}

// isTerminal reports whether stream is a character device other than the null
// device, so a terminal and not a redirection. A character device that is not a
// terminal makes ReadLine return no answer, and the caller declines.
func isTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// Getenv returns the value of an environment variable of this process.
func (System) Getenv(key string) string { return os.Getenv(key) }

// Environ returns the environment of this process as KEY=VALUE entries.
func (System) Environ() []string { return os.Environ() }

// Getwd returns the working directory of this process.
func (System) Getwd() (string, error) { return os.Getwd() }

// UserHomeDir returns the home directory of the current user.
func (System) UserHomeDir() (string, error) { return os.UserHomeDir() }

// Now returns the current time.
func (System) Now() time.Time { return time.Now() }

// GOOS names the operating system, as runtime.GOOS does, so a caller chooses
// the directories of the platform without reading the machine itself.
func (System) GOOS() string { return runtime.GOOS }

// Getuid returns the user id of this process.
func (System) Getuid() int { return os.Getuid() }

// Getgid returns the group id of this process.
func (System) Getgid() int { return os.Getgid() }

// NumCPU returns the number of logical CPUs of this host.
func (System) NumCPU() int { return runtime.NumCPU() }

// Executable returns the absolute path of the executable that started this
// process, with symlinks resolved.
func (System) Executable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}

// Listen announces on the local network address.
func (System) Listen(network, address string) (net.Listener, error) {
	return net.Listen(network, address)
}

// DialContext connects to address on the named network.
func (System) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	var dialer net.Dialer
	return dialer.DialContext(ctx, network, address)
}

// ErrNonPublicAddress reports a connection to an address that is not a public
// unicast address.
var ErrNonPublicAddress = errors.New("connection to a non-public address refused")

// DialPublic connects to address and refuses every resolved address that is
// loopback, private, link-local, multicast or unspecified, so an allowed host
// name cannot reach a service of this machine or its network.
func (System) DialPublic(ctx context.Context, network, address string) (net.Conn, error) {
	dialer := net.Dialer{Control: func(_, resolved string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(resolved)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		if ip == nil || !IsPublicAddress(ip) {
			return fmt.Errorf("%w: %s", ErrNonPublicAddress, host)
		}
		return nil
	}}
	return dialer.DialContext(ctx, network, address)
}

// IsPublicAddress reports whether ip is a public unicast address.
func IsPublicAddress(ip net.IP) bool {
	return !ip.IsLoopback() && !ip.IsPrivate() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() &&
		!ip.IsMulticast() && !ip.IsUnspecified() && !ip.IsInterfaceLocalMulticast()
}

// Stat returns the file information of path, following symlinks.
func (System) Stat(path string) (fs.FileInfo, error) { return os.Stat(path) }

// EvalSymlinks returns path with every symlink resolved.
func (System) EvalSymlinks(path string) (string, error) { return filepath.EvalSymlinks(path) }

// Lstat returns the file information of path without following a final symlink.
func (System) Lstat(path string) (fs.FileInfo, error) { return os.Lstat(path) }

// ReadDir returns the entries of the directory at path, sorted by name.
func (System) ReadDir(path string) ([]fs.DirEntry, error) { return os.ReadDir(path) }

// ReadFile returns the content of the file at path.
func (System) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// OpenRead opens a file for streaming reads.
func (System) OpenRead(path string) (io.ReadCloser, error) { return os.Open(path) }

// ReadPrefix returns at most limit bytes from the start of the file at path, so
// a caller can read the header of a large executable without reading all of it.
func (System) ReadPrefix(path string, limit int) (data []byte, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return io.ReadAll(io.LimitReader(file, int64(limit)))
}

// WriteFile replaces the content of the file at path.
func (System) WriteFile(path string, data []byte, perm fs.FileMode) error {
	return os.WriteFile(path, data, perm)
}

// CreateTemp creates an empty, private file in the temporary directory whose
// name follows pattern, and returns its path.
func (System) CreateTemp(pattern string) (string, error) {
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

// MkdirTemp creates a private directory in the temporary directory whose name
// follows pattern, and returns its path.
func (System) MkdirTemp(pattern string) (string, error) { return os.MkdirTemp("", pattern) }

// Rename moves oldPath to newPath, replacing a file at newPath.
func (System) Rename(oldPath, newPath string) error { return os.Rename(oldPath, newPath) }

// RemoveAll deletes path and everything below it. A path that does not exist is
// not an error.
func (System) RemoveAll(path string) error { return os.RemoveAll(path) }

// Remove deletes the file at path.
func (System) Remove(path string) error { return os.Remove(path) }

// MkdirAll creates the directory at path and every missing parent.
func (System) MkdirAll(path string, perm fs.FileMode) error { return os.MkdirAll(path, perm) }

// LookPath resolves an executable name through the PATH of this process.
func (System) LookPath(file string) (string, error) { return exec.LookPath(file) }

// Run starts name attached to the standard streams of System, waits for it and
// returns its exit code. A nil env inherits the environment of this process.
// A process that starts and exits non-zero is a result, not an error.
func (s System) Run(name string, args, env []string, dir string) (int, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = env
	cmd.Dir = dir
	cmd.Stdin = s.stdin
	cmd.Stdout = s.stdout
	cmd.Stderr = s.stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

// Stream runs name in dir with its output on the output streams of System and
// no input.
func (s System) Stream(name string, args []string, dir string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = s.stdout
	cmd.Stderr = s.stderr
	return cmd.Run()
}

// Output runs name in dir until it exits or ctx ends, and returns its trimmed
// standard output, its trimmed standard error and its exit code. A process that
// starts and exits non-zero is a result, not an error, so a caller can read what
// a failing command printed; the error reports a process that did not run or
// that ctx ended.
func (System) Output(ctx context.Context, name string, args []string, dir string) (stdout, stderr string, code int, err error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	runErr := cmd.Run()
	stdout, stderr = strings.TrimSpace(out.String()), strings.TrimSpace(errOut.String())
	if ctx.Err() != nil {
		return stdout, stderr, 1, ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		return stdout, stderr, exitErr.ExitCode(), nil
	}
	if runErr != nil {
		return stdout, stderr, 1, runErr
	}
	return stdout, stderr, 0, nil
}

// Pipe runs commands as one pipeline in dir until the last exits or ctx ends:
// each command is a program and its arguments, the first reads no input, and
// the standard output of each is the standard input of the next. A nil env
// inherits the environment of this process. It returns the trimmed standard
// output of the last command, the trimmed standard error of every command in
// order and the exit code of the last command that exits non-zero, as a shell
// with the pipefail option reports it. A process that starts and exits non-zero
// is a result, not an error; the error reports an empty pipeline or command, a
// process that did not start, or that ctx ended.
func (System) Pipe(ctx context.Context, dir string, env []string, commands ...[]string) (stdout, stderr string, code int, err error) {
	if len(commands) == 0 || slices.ContainsFunc(commands, func(c []string) bool { return len(c) == 0 }) {
		return "", "", 1, errors.New("oshost: a pipeline needs at least one command, and each command a program")
	}
	cmds := make([]*exec.Cmd, len(commands))
	errOuts := make([]bytes.Buffer, len(commands))
	var out bytes.Buffer
	var ends []*os.File
	closeEnds := func() {
		for _, end := range ends {
			_ = end.Close()
		}
		ends = nil
	}
	defer closeEnds()
	for i, c := range commands {
		cmds[i] = exec.CommandContext(ctx, c[0], c[1:]...)
		cmds[i].Dir, cmds[i].Env, cmds[i].Stderr = dir, env, &errOuts[i]
		if i > 0 {
			r, w, pipeErr := os.Pipe()
			if pipeErr != nil {
				return "", "", 1, pipeErr
			}
			ends = append(ends, r, w)
			cmds[i-1].Stdout, cmds[i].Stdin = w, r
		}
	}
	cmds[len(cmds)-1].Stdout = &out
	started := 0
	var runErr error
	for _, cmd := range cmds {
		if runErr = cmd.Start(); runErr != nil {
			break
		}
		started++
	}
	// Each child holds its own copies of the pipe ends; the copies of this
	// process must close, or a reader never sees the end of its input.
	closeEnds()
	for _, cmd := range cmds[:started] {
		if runErr != nil {
			_ = cmd.Process.Kill()
		}
		var exitErr *exec.ExitError
		if waitErr := cmd.Wait(); errors.As(waitErr, &exitErr) {
			code = exitErr.ExitCode()
		} else if waitErr != nil && runErr == nil {
			runErr = waitErr
		}
	}
	parts := make([]string, 0, len(errOuts))
	for i := range errOuts {
		if text := strings.TrimSpace(errOuts[i].String()); text != "" {
			parts = append(parts, text)
		}
	}
	stdout, stderr = strings.TrimSpace(out.String()), strings.Join(parts, "\n")
	switch {
	case ctx.Err() != nil:
		return stdout, stderr, 1, ctx.Err()
	case runErr != nil:
		return stdout, stderr, 1, runErr
	}
	return stdout, stderr, code, nil
}

// NotifyInterrupt returns a context that ends when the process receives an
// interrupt, a termination or a hangup signal, and the function that stops the
// notification and restores the default handling of those signals.
func (System) NotifyInterrupt(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// Sleep pauses for d, or until ctx ends, which it reports as its error.
func (System) Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Capture runs name in dir and returns its trimmed standard output. A failure
// carries the command line and the trimmed standard error.
func (System) Capture(name string, args []string, dir string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}
