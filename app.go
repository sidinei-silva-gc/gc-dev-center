package main

import (
	"context"
)

// App é a fachada exposta ao frontend. Mantém-se fina: orquestra os pacotes
// internos e não carrega regra de negócio.
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

// startup guarda o contexto do Wails, necessário para emitir eventos.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}
