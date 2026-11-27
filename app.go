package main

import (
	"context"
	"errors"
	"sync"

	"github.com/GamersClub/gc-dev-center/internal/config"
	"github.com/GamersClub/gc-dev-center/internal/doctor"
	"github.com/GamersClub/gc-dev-center/internal/gcstack"
	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

// terminalEvent é o canal por onde a saída dos comandos chega à interface.
// Comandos como `cluster up` levam minutos: a saída é transmitida enquanto roda,
// nunca devolvida no fim.
const terminalEvent = "terminal:line"

// stackRepo é o repositório do GC Stack, clonado por SSH.
const stackRepo = "git@github.com:GamersClub/gc-stack.git"

// App é a fachada exposta ao frontend. É deliberadamente fina: orquestra os
// pacotes internos e não carrega regra de negócio nem chama processo externo —
// isso é responsabilidade de internal/gcstack.
type App struct {
	ctx context.Context

	mu       sync.RWMutex
	cfg      config.Config
	resolver gcstack.Resolver
	runner   *gcstack.Runner
}

func NewApp() *App {
	return &App{}
}

// startup carrega a configuração e monta o resolver e o runner.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}
	// GC_STACK_PATH é só palpite inicial: um app gráfico aberto pelo lançador
	// não herda o ambiente do shell, então a config é que vale.
	a.apply(*cfg)
}

// apply refaz resolver e runner para a configuração dada.
func (a *App) apply(cfg config.Config) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.cfg = cfg
	configured := map[string]string{}
	if cfg.GCBinPath != "" {
		configured["gc"] = cfg.GCBinPath
	}
	a.resolver = gcstack.NewResolver(configured)
	a.runner = gcstack.NewRunner(a.resolver, cfg.StackPath)
}

func (a *App) snapshot() (config.Config, gcstack.Resolver, *gcstack.Runner) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.cfg, a.resolver, a.runner
}

// GetConfig devolve a configuração atual do app.
func (a *App) GetConfig() config.Config {
	cfg, _, _ := a.snapshot()
	return cfg
}

// SetStackPath aponta o app para um gc-stack e persiste a escolha.
func (a *App) SetStackPath(path string) error {
	cfg, _, _ := a.snapshot()
	cfg.StackPath = path

	if err := config.Save(&cfg); err != nil {
		return err
	}
	a.apply(cfg)
	return nil
}

// PickStackFolder abre o seletor de pasta nativo.
func (a *App) PickStackFolder() (string, error) {
	return wails.OpenDirectoryDialog(a.ctx, wails.OpenDialogOptions{
		Title: "Onde está o GC Stack?",
	})
}

// RunDoctor verifica o que o app precisa para funcionar.
func (a *App) RunDoctor() []doctor.Check {
	cfg, resolver, _ := a.snapshot()
	return doctor.Run(a.ctx, resolver, cfg.StackPath)
}

// GetClusterState lê o estado do cluster direto da fonte.
func (a *App) GetClusterState() gcstack.ClusterState {
	cfg, resolver, _ := a.snapshot()
	if cfg.StackPath == "" {
		return gcstack.ClusterState{}
	}
	state, _ := gcstack.ClusterStatus(a.ctx, resolver)
	return state
}

// ListProjects devolve o catálogo com o status de cada projeto resolvido.
func (a *App) ListProjects() ([]gcstack.ProjectView, error) {
	cfg, resolver, _ := a.snapshot()
	if cfg.StackPath == "" {
		return nil, errors.New("o caminho do gc-stack não está configurado")
	}
	return gcstack.Projects(a.ctx, resolver, cfg.StackPath)
}

// RunGC executa um comando do gc, transmitindo a saída para a interface.
func (a *App) RunGC(args []string) error {
	_, _, runner := a.snapshot()
	return a.stream(runner, "gc", args)
}

// CloneStack clona o GC Stack para o diretório escolhido e passa a apontar
// para ele. O clone usa SSH, então a chave do dev é quem autentica.
func (a *App) CloneStack(targetDir string) error {
	_, _, runner := a.snapshot()
	if err := a.stream(runner, "git", []string{"clone", stackRepo, targetDir}); err != nil {
		return err
	}
	return a.SetStackPath(targetDir)
}

// SendInput encaminha o que o dev digitou para o processo em execução. É assim
// que a senha do sudo chega ao comando sem o app guardá-la.
func (a *App) SendInput(text string) error {
	_, _, runner := a.snapshot()
	if runner == nil {
		return errors.New("nenhuma operação em andamento")
	}
	_, err := runner.Write([]byte(text))
	return err
}

// stream roda o comando e reemite cada linha como evento do Wails.
func (a *App) stream(runner *gcstack.Runner, tool string, args []string) error {
	if runner == nil {
		return errors.New("o caminho do gc-stack não está configurado")
	}

	lines := make(chan gcstack.Line, 256)
	done := make(chan error, 1)
	go func() { done <- runner.Run(a.ctx, tool, args, lines) }()

	for line := range lines {
		wails.EventsEmit(a.ctx, terminalEvent, line)
	}
	return <-done
}
