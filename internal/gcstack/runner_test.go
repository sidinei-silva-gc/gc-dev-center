package gcstack

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testRunner(t *testing.T) *Runner {
	t.Helper()
	return NewRunner(Resolver{LookPath: exec.LookPath, ShellLookup: ShellLookup}, t.TempDir())
}

// collect roda o comando e devolve as linhas de texto e a linha final.
func collect(t *testing.T, r *Runner, tool string, args ...string) ([]string, Line) {
	t.Helper()
	out := make(chan Line, 64)
	errc := make(chan error, 1)
	go func() { errc <- r.Run(context.Background(), tool, args, out) }()

	var texts []string
	var final Line
	for line := range out {
		if line.Done {
			final = line
			continue
		}
		texts = append(texts, line.Text)
	}
	if err := <-errc; err != nil {
		t.Fatalf("Run falhou: %v", err)
	}
	return texts, final
}

func TestRunStreamsOutputLines(t *testing.T) {
	texts, final := collect(t, testRunner(t), "echo", "ola")

	if !slicesContainsText(texts, "ola") {
		t.Errorf("esperava a linha %q, recebeu %v", "ola", texts)
	}
	if !final.Done {
		t.Error("esperava uma linha final com Done")
	}
	if final.ExitCode != 0 {
		t.Errorf("esperava ExitCode 0, recebeu %d", final.ExitCode)
	}
}

func TestRunAllocatesATTY(t *testing.T) {
	// Sem TTY o gc perde o spinner e a UI fica muda em esperas de minutos;
	// e o sudo do setup precisa de um terminal para perguntar a senha.
	_, final := collect(t, testRunner(t), "sh", "-c", "test -t 1")

	if final.ExitCode != 0 {
		t.Errorf("a saída padrão deveria ser um terminal, ExitCode %d", final.ExitCode)
	}
}

func TestRunReportsNonZeroExit(t *testing.T) {
	_, final := collect(t, testRunner(t), "sh", "-c", "exit 3")

	if final.ExitCode != 3 {
		t.Errorf("esperava ExitCode 3, recebeu %d", final.ExitCode)
	}
}

func TestRunRejectsBareProjectUp(t *testing.T) {
	out := make(chan Line, 8)
	err := testRunner(t).Run(context.Background(), "gc", []string{"project", "up"}, out)

	if !errors.Is(err, ErrNeedsExplicitNames) {
		t.Errorf("esperava ErrNeedsExplicitNames, recebeu %v", err)
	}
}

func TestRunRejectsBareProjectDown(t *testing.T) {
	out := make(chan Line, 8)
	err := testRunner(t).Run(context.Background(), "gc", []string{"project", "down"}, out)

	if !errors.Is(err, ErrNeedsExplicitNames) {
		t.Errorf("esperava ErrNeedsExplicitNames, recebeu %v", err)
	}
}

// stubRunner aponta o nome "gc" para um script inofensivo. Nenhum teste pode
// invocar o gc real: `project up` mexe no cluster de verdade.
func stubRunner(t *testing.T) *Runner {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, "gc")
	script := "#!/bin/sh\necho \"gc $*\"\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return NewRunner(Resolver{Configured: map[string]string{"gc": stub}}, dir)
}

func TestRunAcceptsProjectUpWithNames(t *testing.T) {
	// A validação só reage ao comando sem nomes; com nomes ela sai do caminho.
	texts, final := collect(t, stubRunner(t), "gc", "project", "up", "mysql")

	if final.ExitCode != 0 {
		t.Errorf("esperava ExitCode 0, recebeu %d", final.ExitCode)
	}
	if !slicesContainsText(texts, "gc project up mysql") {
		t.Errorf("esperava o comando repassado intacto, recebeu %v", texts)
	}
}

func TestRunAcceptsNonGCTool(t *testing.T) {
	out := make(chan Line, 64)
	err := testRunner(t).Run(context.Background(), "git", []string{"project", "up"}, out)

	if errors.Is(err, ErrNeedsExplicitNames) {
		t.Error("a validação é do gc, não de qualquer ferramenta")
	}
}

func TestRunIsSerialized(t *testing.T) {
	r := testRunner(t)
	first := make(chan Line, 64)
	go func() {
		_ = r.Run(context.Background(), "sh", []string{"-c", "echo pronto; sleep 2"}, first)
	}()

	// Espera a primeira linha para saber que o processo já está rodando.
	select {
	case <-first:
	case <-time.After(5 * time.Second):
		t.Fatal("o primeiro comando não produziu saída")
	}

	second := make(chan Line, 8)
	err := r.Run(context.Background(), "echo", []string{"oi"}, second)

	if !errors.Is(err, ErrBusy) {
		t.Errorf("esperava ErrBusy enquanto outra operação roda, recebeu %v", err)
	}
}

func TestRunErrorsWhenToolNotFound(t *testing.T) {
	r := NewRunner(Resolver{
		LookPath:    func(string) (string, error) { return "", errors.New("x") },
		ShellLookup: func(string) (string, error) { return "", errors.New("x") },
	}, t.TempDir())

	out := make(chan Line, 8)
	if err := r.Run(context.Background(), "gc", []string{"doctor"}, out); err == nil {
		t.Error("esperava erro quando a ferramenta não existe")
	}
}

func slicesContainsText(lines []string, want string) bool {
	for _, l := range lines {
		if strings.Contains(l, want) {
			return true
		}
	}
	return false
}

func TestRunStreamsOutputBeforeAnyNewlineArrives(t *testing.T) {
	// O sudo escreve "[sudo] password for X: " sem quebra de linha e trava
	// lendo. Enquadrar a saída em linhas esconderia o prompt para sempre: o
	// terminal ficaria em branco e o dev não teria onde digitar.
	out := make(chan Line, 64)
	errc := make(chan error, 1)
	go func() {
		errc <- testRunner(t).Run(context.Background(), "sh",
			[]string{"-c", `printf "senha: "; sleep 2; echo ""`}, out)
	}()

	deadline := time.After(1 * time.Second)
	for {
		select {
		case line := <-out:
			if !line.Done && strings.Contains(line.Text, "senha: ") {
				<-errc
				return // chegou antes do processo terminar, que é o ponto
			}
		case <-deadline:
			t.Fatal("o prompt sem quebra de linha não chegou à interface")
		}
	}
}

func TestRunReturnsEvenWhenAChildHoldsTheTTYOpen(t *testing.T) {
	// Scripts .stack sobem docker build, helm e git em segundo plano. Qualquer
	// processo herdado segura o lado escravo do pty, então o EOF não chega
	// quando o gc sai. Esperar por ele travaria o runner para sempre.
	done := make(chan error, 1)
	go func() {
		out := make(chan Line, 64)
		go func() {
			for range out {
			}
		}()
		done <- testRunner(t).Run(context.Background(), "sh",
			[]string{"-c", "sleep 10 & echo pronto"}, out)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run falhou: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run não retornou: ficou preso esperando EOF de um processo em segundo plano")
	}
}

func TestRunIgnoresCancellationOfTheCallerContext(t *testing.T) {
	// Fechar a janela cancela o contexto do Wails. Matar o gc no meio de um
	// helm install deixa release órfã — a cicatriz que a spec cita como motivo
	// para não haver cancelamento nesta fase.
	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan Line, 64)
	errc := make(chan error, 1)
	go func() {
		errc <- testRunner(t).Run(ctx, "sh", []string{"-c", "sleep 1; echo terminei"}, out)
	}()

	cancel()

	var finished bool
	for line := range out {
		if !line.Done && strings.Contains(line.Text, "terminei") {
			finished = true
		}
	}
	if err := <-errc; err != nil {
		t.Fatalf("Run falhou: %v", err)
	}
	if !finished {
		t.Error("o comando foi interrompido pelo cancelamento do chamador")
	}
}

func TestSetStackPathIsRefusedWhileBusy(t *testing.T) {
	// Trocar o caminho monta um runner novo; o antigo seguiria rodando com o
	// mutex dele, liberando uma segunda execução em paralelo — e o SendInput
	// passaria a apontar para o runner errado, perdendo a senha digitada.
	r := testRunner(t)
	first := make(chan Line, 64)
	go func() {
		_ = r.Run(context.Background(), "sh", []string{"-c", "echo pronto; sleep 2"}, first)
	}()

	select {
	case <-first:
	case <-time.After(5 * time.Second):
		t.Fatal("o primeiro comando não produziu saída")
	}

	if err := r.SetStackPath(t.TempDir()); !errors.Is(err, ErrBusy) {
		t.Errorf("esperava ErrBusy ao trocar o caminho com operação em curso, recebeu %v", err)
	}
}

func TestSetStackPathSucceedsWhenIdle(t *testing.T) {
	r := testRunner(t)
	dir := t.TempDir()

	if err := r.SetStackPath(dir); err != nil {
		t.Fatalf("SetStackPath falhou: %v", err)
	}
	if r.StackPath() != dir {
		t.Errorf("esperava %q, recebeu %q", dir, r.StackPath())
	}
}
