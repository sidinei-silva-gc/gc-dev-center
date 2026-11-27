package gcstack

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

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

// ptyDrainGrace é quanto tempo esperamos pela saída que ainda estava em trânsito
// depois que o processo saiu.
const ptyDrainGrace = 200 * time.Millisecond

// Dimensões do pseudoterminal. Sem tamanho explícito o pty nasce 0×0 e as
// ferramentas que desenham barra de progresso não têm onde desenhar.
var ptySize = &pty.Winsize{Rows: 40, Cols: 140}

// Line é um pedaço de saída de um comando, ou o seu encerramento.
//
// Text é um trecho cru do terminal, não uma linha: o prompt do sudo não termina
// em quebra de linha, e enquadrar a saída em linhas o esconderia até o processo
// acabar — que nunca acontece, porque ele está justamente esperando a senha.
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
	resolver Resolver

	// mu serializa as execuções: uma mutação por vez.
	mu sync.Mutex

	// pathMu protege o caminho do gc-stack, que pode ser trocado pela interface.
	pathMu    sync.RWMutex
	stackPath string

	// ptyMu protege o ponteiro do terminal, que Write lê de outra goroutine.
	ptyMu sync.Mutex
	pty   *os.File
}

func NewRunner(r Resolver, stackPath string) *Runner {
	return &Runner{resolver: r, stackPath: stackPath}
}

// StackPath devolve o caminho do gc-stack em uso.
func (r *Runner) StackPath() string {
	r.pathMu.RLock()
	defer r.pathMu.RUnlock()
	return r.stackPath
}

// SetStackPath troca o gc-stack de destino.
//
// É recusado durante uma operação: trocar o runner no meio do caminho liberaria
// uma segunda execução em paralelo e faria o SendInput apontar para o processo
// errado, perdendo a senha que o dev acabou de digitar.
func (r *Runner) SetStackPath(path string) error {
	if !r.mu.TryLock() {
		return ErrBusy
	}
	defer r.mu.Unlock()

	r.pathMu.Lock()
	defer r.pathMu.Unlock()
	r.stackPath = path
	return nil
}

// Run executa a ferramenta e envia a saída para out, fechando o canal ao fim.
// O último envio tem Done true e o código de saída.
//
// ctx serve para o chamador, não para matar o processo: fechar a janela não pode
// interromper um `helm install` pela metade e deixar release órfã. Não há
// cancelamento nesta fase, por decisão da spec.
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

	stackPath := r.StackPath()

	cmd := exec.Command(path, args...)
	cmd.Env = append(ChildEnv(stackPath), "TERM=xterm-256color")
	cmd.Dir = stackPath

	tty, err := pty.StartWithSize(cmd, ptySize)
	if err != nil {
		out <- Line{Done: true, ExitCode: -1}
		return err
	}
	r.setPTY(tty)
	defer r.setPTY(nil)

	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	drained := make(chan struct{})
	go func() {
		defer close(drained)
		streamOutput(tty, out)
	}()

	// O EOF do pty só chega quando todo mundo larga o lado escravo, e os scripts
	// .stack sobem docker build, helm e git em segundo plano. Esperar por ele
	// prenderia o runner para sempre, então a saída do processo é quem manda.
	waitErr := <-exited
	select {
	case <-drained:
	case <-time.After(ptyDrainGrace):
		_ = tty.Close()
		<-drained
	}
	_ = tty.Close()

	out <- Line{Done: true, ExitCode: exitCode(waitErr)}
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

// streamOutput lê o terminal em pedaços crus, sem esperar quebra de linha.
func streamOutput(tty io.Reader, out chan<- Line) {
	buf := make([]byte, 8192)
	for {
		n, err := tty.Read(buf)
		if n > 0 {
			out <- Line{Text: string(buf[:n])}
		}
		if err != nil {
			return
		}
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
