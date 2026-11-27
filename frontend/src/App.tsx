import { useCallback, useEffect, useRef, useState } from "react";
import { Sidebar, type Area } from "./components/Sidebar";
import { Terminal } from "./components/Terminal";
import { useTheme } from "./hooks/useTheme";
import { GetClusterState } from "../wailsjs/go/main/App";
import type { gcstack } from "../wailsjs/go/models";

const CLUSTER_REFRESH_MS = 10_000;

export default function App() {
  const { theme, toggle } = useTheme();
  const [area, setArea] = useState<Area>("ambiente");
  const [cluster, setCluster] = useState<gcstack.ClusterState | null>(null);
  const [terminalOpen, setTerminalOpen] = useState(true);

  const refreshCluster = useCallback(async () => {
    try {
      setCluster(await GetClusterState());
    } catch {
      // Ler o cluster nunca derruba a tela: a leitura seguinte tenta de novo.
    }
  }, []);

  useEffect(() => {
    void refreshCluster();
    const timer = setInterval(() => void refreshCluster(), CLUSTER_REFRESH_MS);
    return () => clearInterval(timer);
  }, [refreshCluster]);

  return (
    <div className="flex h-full">
      <Sidebar
        current={area}
        onNavigate={setArea}
        cluster={cluster}
        theme={theme}
        onToggleTheme={toggle}
      />

      <div className="flex min-w-0 flex-1 flex-col">
        <main className="min-h-0 flex-1 overflow-y-auto">
          <Placeholder area={area} />
        </main>

        <TerminalDrawer open={terminalOpen} onToggle={() => setTerminalOpen((v) => !v)} theme={theme} />
      </div>
    </div>
  );
}

/**
 * Gaveta do terminal.
 *
 * Fica montada o tempo todo, inclusive recolhida: é por onde toda operação se
 * mostra, e desmontá-la perderia a saída de um comando em andamento.
 */
function TerminalDrawer({
  open,
  onToggle,
  theme,
}: {
  open: boolean;
  onToggle: () => void;
  theme: ReturnType<typeof useTheme>["theme"];
}) {
  const height = useRef(260);

  return (
    <section
      className="shrink-0 border-t border-line bg-surface"
      style={{ height: open ? height.current : 33 }}
      aria-label="Saída dos comandos"
    >
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={open}
        className="flex h-8 w-full items-center justify-between px-4 text-xs text-muted hover:text-ink"
      >
        <span className="font-medium">Terminal</span>
        <span className="text-faint">{open ? "recolher" : "expandir"}</span>
      </button>

      <div className="h-[calc(100%-2rem)]" hidden={!open}>
        <Terminal theme={theme} />
      </div>
    </section>
  );
}

function Placeholder({ area }: { area: Area }) {
  return (
    <div className="px-8 py-7 text-sm text-muted">
      A área <span className="text-ink">{area}</span> entra nas próximas tarefas.
    </div>
  );
}
