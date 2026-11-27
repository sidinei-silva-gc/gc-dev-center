import type { gcstack } from "../../wailsjs/go/models";
import { StatusMark } from "./StatusMark";
import type { Theme } from "../hooks/useTheme";

export type Area = "ambiente" | "diagnostico" | "cluster" | "projetos";

const areas: { id: Area; label: string; hint: string }[] = [
  { id: "ambiente", label: "Ambiente", hint: "Onde está o GC Stack" },
  { id: "diagnostico", label: "Diagnóstico", hint: "Ferramentas e dependências" },
  { id: "cluster", label: "Cluster", hint: "Estado do kind e do registry" },
  { id: "projetos", label: "Projetos", hint: "Serviços, plataforma e stacks" },
];

type Props = {
  current: Area;
  onNavigate: (area: Area) => void;
  cluster: gcstack.ClusterState | null;
  theme: Theme;
  onToggleTheme: () => void;
};

/**
 * Barra lateral.
 *
 * O pé dela é uma leitura viva do cluster, presente em todas as áreas: é o que
 * o dev quer saber o tempo todo sem navegar para lugar nenhum.
 */
export function Sidebar({ current, onNavigate, cluster, theme, onToggleTheme }: Props) {
  return (
    <nav className="flex w-60 shrink-0 flex-col border-r border-line bg-surface">
      <div className="px-5 pt-5 pb-6">
        <div className="text-[15px] font-semibold tracking-tight">GC Dev Center</div>
        <div className="text-xs text-faint">Ambiente local da Gamers Club</div>
      </div>

      <ul className="flex-1 px-2">
        {areas.map((area) => {
          const active = area.id === current;
          return (
            <li key={area.id}>
              <button
                type="button"
                onClick={() => onNavigate(area.id)}
                aria-current={active ? "page" : undefined}
                className={`mb-0.5 w-full rounded-panel px-3 py-2 text-left transition-colors ${
                  active ? "bg-raised text-ink" : "text-muted hover:bg-raised/60 hover:text-ink"
                }`}
              >
                <span className="block text-sm font-medium">{area.label}</span>
                <span className="block text-xs text-faint">{area.hint}</span>
              </button>
            </li>
          );
        })}
      </ul>

      <ClusterVitals cluster={cluster} />

      <div className="border-t border-line px-3 py-2">
        <button
          type="button"
          onClick={onToggleTheme}
          className="w-full rounded-panel px-2 py-1.5 text-left text-xs text-muted hover:bg-raised hover:text-ink"
        >
          {theme === "dark" ? "Usar tema claro" : "Usar tema escuro"}
        </button>
      </div>
    </nav>
  );
}

function ClusterVitals({ cluster }: { cluster: gcstack.ClusterState | null }) {
  if (!cluster) {
    return (
      <div className="border-t border-line px-5 py-4 text-xs text-faint">
        Lendo o estado do cluster…
      </div>
    );
  }

  const healthy = cluster.up && cluster.ingressReady && cluster.registryUp;

  return (
    <div className="border-t border-line px-5 py-4">
      <div className="flex items-center gap-2 text-sm">
        <StatusMark status={cluster.up ? (healthy ? "rodando" : "parcial") : "parado"} />
        <span className="font-medium">{cluster.up ? "Cluster de pé" : "Cluster parado"}</span>
      </div>

      {cluster.up && (
        <dl className="mt-2 space-y-1 text-xs text-muted">
          <Vital label="Releases" value={`${cluster.healthyReleases} de ${cluster.totalReleases}`} />
          <Vital label="Registry" value={cluster.registryUp ? "ativo" : "fora do ar"} />
          <Vital label="Ingress" value={cluster.ingressReady ? "pronto" : "não respondeu"} />
        </dl>
      )}
    </div>
  );
}

function Vital({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-faint">{label}</dt>
      <dd className="font-mono tabular-nums">{value}</dd>
    </div>
  );
}
