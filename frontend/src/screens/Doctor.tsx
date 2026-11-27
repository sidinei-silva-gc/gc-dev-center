import { Button, Panel, Screen } from "../components/Screen";
import { RunDoctorCLI } from "../../wailsjs/go/main/App";
import type { doctor } from "../../wailsjs/go/models";

type Props = {
  checks: doctor.Check[];
  busy: boolean;
  onRecheck: () => void;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
};

export function Doctor({ checks, busy, onRecheck, run }: Props) {
  const failing = checks.filter((c) => !c.ok).length;

  return (
    <Screen
      title="Diagnóstico"
      lead={
        failing === 0
          ? "O app encontra e consegue executar tudo de que precisa."
          : `${failing} ${failing === 1 ? "item precisa" : "itens precisam"} de atenção antes de o app funcionar por completo.`
      }
      actions={
        <>
          <Button onClick={onRecheck} disabled={busy}>
            Verificar de novo
          </Button>
          <Button onClick={() => void run(RunDoctorCLI)} disabled={busy}>
            Rodar gc doctor
          </Button>
        </>
      }
    >
      <div className="max-w-[80ch] space-y-4">
        <Panel>
          <ul className="divide-y divide-line">
            {checks.map((check) => (
              <li key={check.name} className="flex items-baseline gap-3 px-4 py-2.5">
                <span
                  aria-hidden="true"
                  className="mt-1.5 size-2 shrink-0 rounded-full"
                  style={{ background: check.ok ? "var(--color-up)" : "var(--color-alert)" }}
                />
                <span className="w-44 shrink-0 text-sm">{check.name}</span>
                <span className="min-w-0 flex-1 truncate font-mono text-xs text-muted" title={check.detail}>
                  {check.detail}
                </span>
                <span className="sr-only">{check.ok ? "ok" : "falha"}</span>
              </li>
            ))}
          </ul>
        </Panel>

        <p className="text-sm text-muted">
          Este diagnóstico responde uma pergunta só: o app consegue rodar estas ferramentas?
          Versões mínimas e o estado do cluster são assunto do <code className="font-mono">gc doctor</code>,
          que conhece os números certos e os mantém atualizados.
        </p>
      </div>
    </Screen>
  );
}
