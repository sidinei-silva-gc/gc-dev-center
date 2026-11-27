import { useState } from "react";
import { Button, Panel, Screen } from "../components/Screen";
import { StatusMark } from "../components/StatusMark";
import { RunGC } from "../../wailsjs/go/main/App";
import type { gcstack } from "../../wailsjs/go/models";

type Props = {
  cluster: gcstack.ClusterState | null;
  busy: boolean;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
};

export function Cluster({ cluster, busy, run }: Props) {
  const [confirmingDown, setConfirmingDown] = useState(false);
  const up = cluster?.up ?? false;

  return (
    <Screen
      title="Cluster"
      lead={
        up
          ? "O cluster local está no ar. Daqui você vê se ele está realmente utilizável, não só se existe."
          : "O cluster local não está no ar. Suba-o antes de subir qualquer projeto."
      }
      actions={
        up ? (
          <Button variant="danger" onClick={() => setConfirmingDown(true)} disabled={busy}>
            Descer cluster
          </Button>
        ) : (
          <Button variant="primary" onClick={() => void run(() => RunGC(["cluster", "up"]))} disabled={busy}>
            Subir cluster
          </Button>
        )
      }
    >
      <div className="max-w-[80ch] space-y-4">
        {confirmingDown && (
          <ConfirmDown
            busy={busy}
            onCancel={() => setConfirmingDown(false)}
            onConfirm={() => {
              setConfirmingDown(false);
              void run(() => RunGC(["cluster", "down"]));
            }}
          />
        )}

        <Panel>
          <dl className="divide-y divide-line">
            <Vital
              label="Cluster"
              value={up ? "no ar" : "parado"}
              status={up ? "rodando" : "parado"}
            />
            <Vital
              label="Registry local"
              value={cluster?.registryUp ? "ativo" : "fora do ar"}
              status={cluster?.registryUp ? "rodando" : "parado"}
            />
            <Vital
              label="Ingress"
              value={cluster?.ingressReady ? "pronto para receber rotas" : "não respondeu"}
              status={cluster?.ingressReady ? "rodando" : "parado"}
            />
            <Vital
              label="Releases saudáveis"
              value={`${cluster?.healthyReleases ?? 0} de ${cluster?.totalReleases ?? 0}`}
              status={releasesStatus(cluster)}
            />
          </dl>
        </Panel>

        {up && (cluster?.nodes?.length ?? 0) > 0 && (
          <Panel>
            <ul className="divide-y divide-line">
              {cluster?.nodes?.map((node) => (
                <li key={node.name} className="flex items-center gap-3 px-4 py-2.5">
                  <StatusMark status={node.status === "Ready" ? "rodando" : "parado"} />
                  <span className="flex-1 font-mono text-xs">{node.name}</span>
                  <span className="text-xs text-muted">{node.status}</span>
                </li>
              ))}
            </ul>
          </Panel>
        )}

        {up && !cluster?.ingressReady && (
          <p className="text-sm text-muted">
            Sem o ingress pronto, subir um projeto que publica rota falha no webhook de
            admissão. Vale esperar alguns segundos e verificar de novo antes de insistir.
          </p>
        )}
      </div>
    </Screen>
  );
}

function releasesStatus(cluster: gcstack.ClusterState | null) {
  if (!cluster?.totalReleases) return "parado" as const;
  return cluster.healthyReleases === cluster.totalReleases ? ("rodando" as const) : ("parcial" as const);
}

function Vital({
  label,
  value,
  status,
}: {
  label: string;
  value: string;
  status: "rodando" | "parcial" | "parado";
}) {
  return (
    <div className="flex items-center gap-3 px-4 py-2.5">
      <StatusMark status={status} />
      <dt className="w-48 shrink-0 text-sm">{label}</dt>
      <dd className="font-mono text-xs text-muted">{value}</dd>
    </div>
  );
}

/**
 * O gc-stack não tem "pausar": `gc cluster down` é `kind delete cluster` mais a
 * remoção do registry. A confirmação diz isso com todas as letras, porque o
 * botão parece reversível e não é.
 */
function ConfirmDown({
  busy,
  onCancel,
  onConfirm,
}: {
  busy: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  return (
    <Panel>
      <div className="border-l-2 border-alert p-5">
        <h2 className="text-sm font-semibold">Descer o cluster destrói o cluster</h2>
        <p className="mt-1 text-sm text-muted">
          O GC Stack não tem pausa: descer apaga o cluster e remove o registry local. Tudo
          que estiver rodando vai junto, e subir de novo refaz o ambiente do zero.
        </p>
        <div className="mt-4 flex gap-2">
          <Button variant="danger" onClick={onConfirm} disabled={busy}>
            Apagar o cluster
          </Button>
          <Button onClick={onCancel} disabled={busy}>
            Manter no ar
          </Button>
        </div>
      </div>
    </Panel>
  );
}
