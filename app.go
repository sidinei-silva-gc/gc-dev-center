package main

import (
	"context"
	"errors"
	"strings"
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
	_ = a.apply(*cfg)
}

// apply monta resolver e runner na primeira vez, e depois só atualiza o caminho.
//
// O runner é um só pela vida do app. Criar um novo liberaria o mutex do antigo
// — deixando duas execuções correrem em paralelo sobre as mesmas dependências —
// e faria o SendInput apontar para o processo errado, engolindo a senha que o
// dev acabou de digitar num prompt de sudo ainda na tela.
func (a *App) apply(cfg config.Config) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.runner == nil {
		configured := map[string]string{}
		if cfg.GCBinPath != "" {
			configured["gc"] = cfg.GCBinPath
		}
		a.resolver = gcstack.NewResolver(configured)
		a.runner = gcstack.NewRunner(a.resolver, cfg.StackPath)
		a.cfg = cfg
		return nil
	}

	if err := a.runner.SetStackPath(cfg.StackPath); err != nil {
		return err
	}
	a.cfg = cfg
	return nil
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
//
// A troca é aplicada antes de gravar: se houver operação em curso ela é
// recusada, e gravar uma configuração que o app não está usando mentiria.
func (a *App) SetStackPath(path string) error {
	cfg, _, _ := a.snapshot()
	cfg.StackPath = path

	if err := a.apply(cfg); err != nil {
		return err
	}
	return config.Save(&cfg)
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
	state, _ := gcstack.ClusterStatus(a.ctx, resolver, cfg.StackPath)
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

// StartProject sobe um projeto pelo id do catálogo.
func (a *App) StartProject(id string) error {
	project, err := a.findProject(id)
	if err != nil {
		return err
	}
	return a.RunGC(gcstack.UpArgs(project))
}

// StopProject desce um projeto pelo id do catálogo.
//
// Um bundle vira a lista das suas dependências: `gc project down` não percorre
// dependências e o `down` de um bundle é `echo ok`, então mandar o bundle
// derrubaria nada e ainda sairia com sucesso.
func (a *App) StopProject(id string) error {
	project, err := a.findProject(id)
	if err != nil {
		return err
	}
	args := gcstack.DownArgs(project)
	if len(args) == 0 {
		return errors.New("este conjunto não tem projetos para descer")
	}
	return a.RunGC(args)
}

// CloneProject clona um projeto do GitHub para dentro do gc-stack.
//
// Recebe um nome digitado porque o gc-stack não mantém catálogo de projetos não
// clonados: ele enumera os diretórios que existem, e um projeto que você nunca
// clonou simplesmente não está lá para ser listado.
func (a *App) CloneProject(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("informe o nome do projeto")
	}
	return a.RunGC([]string{"project", "init", name})
}

func (a *App) findProject(id string) (gcstack.Project, error) {
	cfg, _, _ := a.snapshot()
	if cfg.StackPath == "" {
		return gcstack.Project{}, errors.New("o caminho do gc-stack não está configurado")
	}

	projects, err := gcstack.Catalog(cfg.StackPath)
	if err != nil {
		return gcstack.Project{}, err
	}
	for _, project := range projects {
		if project.ID == id {
			return project, nil
		}
	}
	return gcstack.Project{}, errors.New("projeto não encontrado no catálogo: " + id)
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

// RunSetup roda o setup.sh do gc-stack no terminal embutido.
//
// O script precisa ser *sourced* — ele usa `return`, não `exit` — e pede sudo
// no meio do caminho. Por isso roda num PTY: o sudo pergunta no terminal e o dev
// responde ali, sem o app tocar na senha.
//
// Ele escreve tanto no .zshrc quanto no .bashrc, então o shell que o executa
// não muda o resultado.
func (a *App) RunSetup() error {
	cfg, _, runner := a.snapshot()
	if cfg.StackPath == "" {
		return errors.New("o caminho do gc-stack não está configurado")
	}
	return a.stream(runner, "bash", []string{"-lc", "cd " + shellQuote(cfg.StackPath) + " && source ./setup.sh"})
}

// RunDoctorCLI roda o `gc doctor` e joga a saída crua no terminal.
//
// É o segundo nível do diagnóstico: os mínimos de versão vivem no gc-stack e
// são checados por ele, nunca replicados aqui.
func (a *App) RunDoctorCLI() error {
	return a.RunGC([]string{"doctor"})
}

// shellQuote protege um caminho com espaços ao montar a linha de comando.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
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
