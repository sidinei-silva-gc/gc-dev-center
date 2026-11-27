package gcstack

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/creack/pty"
)

var (
	// ErrBusy sinaliza que já há uma operação em andamento. O gc resolve
	// dependências sozinho; invocações paralelas correm sobre as mesmas.
	ErrBusy = errors.New("já existe uma operação em andamento")
	// ErrNeedsExplicitNames protege contra `gc project up` sem argumento, que
	// abre um multi-select interativo e trava o PTY esperando teclado.
	ErrNeedsExplicitNames = errors.New("project up/down exige nomes explícitos")
)

// Line é uma linha de saída de um comando, ou o seu encerramento.
type Line struct {
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	ExitCode int    `json:"exitCode"`
}

// Runner executa comandos externos num pseudoterminal e transmite a saída.
//
// PTY e não pipes: sem TTY o gc desliga o spinner e a UI fica muda durante
// esperas de minutos, e o sudo do setup precisa de um terminal para perguntar
// a senha. O terminal embutido é a UI de senha; nada é guardado pelo app.
type Runner struct {
	resolver  Resolver
	stackPath string

	// mu serializa as execuções: uma mutação por vez.
	mu sync.Mutex
	// ptyMu protege o ponteiro do terminal, que Write lê de outra goroutine.
	ptyMu sync.Mutex
	pty   *os.File
}

func NewRunner(r Resolver, stackPath string) *Runner {
	return &Runner{resolver: r, stackPath: stackPath}
}

// Run executa a ferramenta e envia cada linha para out, fechando o canal ao fim.
// A última linha tem Done true e o código de saída.
func (r *Runner) Run(ctx context.Context, tool string, args []string, out chan<- Line) error {
	if err := validateArgs(tool, args); err != nil {
		close(out)
		return err
	}

	path, err := r.resolver.Resolve(tool)
	if err != nil {
		close(out)
		return err
	}

	if !r.mu.TryLock() {
		close(out)
		return ErrBusy
	}
	defer r.mu.Unlock()
	defer close(out)

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = ChildEnv(r.stackPath)
	cmd.Dir = r.stackPath

	tty, err := pty.Start(cmd)
	if err != nil {
		return err
	}
	r.setPTY(tty)
	defer r.setPTY(nil)

	stream(tty, out)

	err = cmd.Wait()
	_ = tty.Close()

	out <- Line{Done: true, ExitCode: exitCode(err)}
	return nil
}

// Write encaminha o que o usuário digitou para o processo, que é como a senha
// do sudo chega ao comando sem passar pelo app.
func (r *Runner) Write(p []byte) (int, error) {
	r.ptyMu.Lock()
	tty := r.pty
	r.ptyMu.Unlock()

	if tty == nil {
		return 0, errors.New("nenhuma operação em andamento")
	}
	return tty.Write(p)
}

func (r *Runner) setPTY(f *os.File) {
	r.ptyMu.Lock()
	r.pty = f
	r.ptyMu.Unlock()
}

// stream lê o PTY até o fim. O terminal devolve CRLF, que é ruído para quem só
// quer a linha.
func stream(tty io.Reader, out chan<- Line) {
	scanner := bufio.NewScanner(tty)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		out <- Line{Text: strings.TrimRight(scanner.Text(), "\r")}
	}
}

// validateArgs recusa as formas do gc que abrem TUI interativa.
func validateArgs(tool string, args []string) error {
	if tool != "gc" || len(args) < 2 {
		return nil
	}
	if args[0] == "project" && (args[1] == "up" || args[1] == "down") && len(args) == 2 {
		return ErrNeedsExplicitNames
	}
	return nil
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
