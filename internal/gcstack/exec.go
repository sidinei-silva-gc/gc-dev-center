package gcstack

import (
	"context"
	"os/exec"
	"time"
)

// readTimeout é o teto de cada leitura de estado.
//
// A interface relê o cluster a cada 10s. Um kubectl preso contra uma API que
// aceita a conexão e não responde — o caso "cluster travado" — empilharia
// processos a cada tique até o app ficar inutilizável.
//
// É variável para o teste poder encurtá-la.
var readTimeout = 8 * time.Second

// killGrace é quanto esperamos depois de matar o processo antes de desistir dos
// canos. Matar o filho direto não mata netos: um `sleep` deixado por um script
// segura a saída aberta e prenderia a leitura mesmo depois do kill.
const killGrace = 500 * time.Millisecond

// readCommand roda um comando de leitura e devolve a saída.
//
// O ambiente vem do shell de login, igual ao do runner: um app gráfico não
// herda o ambiente do dev, e um KUBECONFIG exportado no .zshrc é invisível para
// a janela. Como toda falha de leitura vira "não está de pé", um ambiente errado
// se disfarçaria de cluster parado, sem sintoma nenhum para investigar.
//
// Sem diretório de trabalho de propósito: leitura não precisa de um, e apontar
// para um caminho que pode ter sido apagado faria todo comando falhar no chdir.
func readCommand(ctx context.Context, r Resolver, stackPath, tool string, args ...string) ([]byte, error) {
	path, err := r.Resolve(tool)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = ChildEnv(stackPath)
	cmd.WaitDelay = killGrace
	return cmd.Output()
}
