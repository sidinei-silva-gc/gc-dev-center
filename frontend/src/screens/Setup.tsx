import { useState } from "react";
import { Button, Panel, Screen } from "../components/Screen";
import {
  CloneStack,
  PickStackFolder,
  RunSetup,
  SetStackPath,
} from "../../wailsjs/go/main/App";
import type { config, doctor } from "../../wailsjs/go/models";

type Stage = "sem-stack" | "sem-gc" | "pronto";

/**
 * Decide em que etapa da instalação o ambiente está.
 *
 * "Clonado mas não configurado" é um estado real e comum: o repositório existe
 * e o `gc` ainda não está no PATH, porque é o setup.sh quem o instala.
 */
function stageOf(cfg: config.Config | null, checks: doctor.Check[]): Stage {
  const stack = checks.find((c) => c.name === "gc-stack");
  if (!cfg?.stackPath || !stack?.ok) return "sem-stack";

  const gc = checks.find((c) => c.name === "gc");
  if (!gc?.ok) return "sem-gc";

  return "pronto";
}

type Props = {
  config: config.Config | null;
  checks: doctor.Check[];
  busy: boolean;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
};

export function Setup({ config: cfg, checks, busy, run }: Props) {
  const [error, setError] = useState<string | null>(null);
  const stage = stageOf(cfg, checks);

  async function attempt(action: () => Promise<unknown>) {
    const failure = await run(action);
    setError(failure ? failure.message : null);
  }

  const pickExisting = () =>
    attempt(async () => {
      const dir = await PickStackFolder();
      if (dir) await SetStackPath(dir);
    });

  const cloneFresh = () =>
    attempt(async () => {
      const parent = await PickStackFolder();
      if (parent) await CloneStack(`${parent}/gc-stack`);
    });

  return (
    <Screen
      title="Ambiente"
      lead="O GC Dev Center opera o GC Stack. Primeiro ele precisa saber onde o GC Stack está e se ele já foi instalado."
    >
      <div className="max-w-[72ch] space-y-4">
        {stage === "sem-stack" && (
          <Panel>
            <div className="p-5">
              <h2 className="text-sm font-semibold">Apontar o GC Stack</h2>
              <p className="mt-1 text-sm text-muted">
                Se você já tem o repositório na máquina, escolha a pasta. Se ainda não tem,
                o app clona por SSH usando a sua chave do GitHub.
              </p>
              <div className="mt-4 flex gap-2">
                <Button variant="primary" onClick={pickExisting} disabled={busy}>
                  Escolher pasta
                </Button>
                <Button onClick={cloneFresh} disabled={busy}>
                  Clonar do GitHub
                </Button>
              </div>
            </div>
          </Panel>
        )}

        {stage === "sem-gc" && (
          <Panel>
            <div className="p-5">
              <h2 className="text-sm font-semibold">Instalar a CLI</h2>
              <p className="mt-1 text-sm text-muted">
                O repositório está em {cfg?.stackPath}, mas o comando <code className="font-mono">gc</code>{" "}
                ainda não existe. Quem o instala é o <code className="font-mono">setup.sh</code>.
              </p>
              <p className="mt-3 text-sm text-muted">
                O script pede a sua senha de administrador no meio do caminho. Ele vai
                perguntar no terminal abaixo — digite ali. O app não guarda nem lê a senha.
              </p>
              <div className="mt-4">
                <Button variant="primary" onClick={() => attempt(RunSetup)} disabled={busy}>
                  Rodar o setup
                </Button>
              </div>
            </div>
          </Panel>
        )}

        {stage === "pronto" && (
          <Panel>
            <div className="p-5">
              <h2 className="text-sm font-semibold">Tudo instalado</h2>
              <p className="mt-1 text-sm text-muted">
                O GC Stack está em{" "}
                <span className="font-mono text-ink">{cfg?.stackPath}</span> e a CLI responde.
                Vá para Cluster para subir o ambiente.
              </p>
              <div className="mt-4">
                <Button onClick={pickExisting} disabled={busy}>
                  Trocar de pasta
                </Button>
              </div>
            </div>
          </Panel>
        )}

        {error && (
          <p className="text-sm text-alert" role="alert">
            {error}
          </p>
        )}
      </div>
    </Screen>
  );
}
