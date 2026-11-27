import { useCallback, useEffect, useRef, useState } from "react";
import { Sidebar, type Area } from "./components/Sidebar";
import { Terminal } from "./components/Terminal";
import { Setup } from "./screens/Setup";
import { Doctor } from "./screens/Doctor";
import { Cluster } from "./screens/Cluster";
import { Projects } from "./screens/Projects";
import { useTheme } from "./hooks/useTheme";
import { GetClusterState, GetConfig, ListProjects, RunDoctor } from "../wailsjs/go/main/App";
import type { config, doctor, gcstack } from "../wailsjs/go/models";

const CLUSTER_REFRESH_MS = 10_000;

export default function App() {
  const { theme, toggle } = useTheme();
  const [area, setArea] = useState<Area>("ambiente");
  const [cluster, setCluster] = useState<gcstack.ClusterState | null>(null);
  const [cfg, setCfg] = useState<config.Config | null>(null);
  const [checks, setChecks] = useState<doctor.Check[]>([]);
  const [projects, setProjects] = useState<gcstack.ProjectView[]>([]);
  const [projectsError, setProjectsError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [terminalOpen, setTerminalOpen] = useState(true);

  const refreshCluster = useCallback(async () => {
    try {
      setCluster(await GetClusterState());
    } catch {
      // Ler o cluster nunca derruba a tela: a leitura seguinte tenta de novo.
    }
  }, []);

  const refreshProjects = useCallback(async () => {
    try {
      setProjects(await ListProjects());
      setProjectsError(null);
    } catch (err) {
      setProjects([]);
      setProjectsError(String(err));
    }
  }, []);

  const refreshEnvironment = useCallback(async () => {
    try {
      const [nextConfig, nextChecks] = await Promise.all([GetConfig(), RunDoctor()]);
      setCfg(nextConfig);
      setChecks(nextChecks);
    } catch {
      // Idem: o diagnóstico é a própria descrição de um ambiente quebrado.
    }
  }, []);

  /**
   * Roda uma ação que mexe no ambiente, bloqueando outras enquanto isso.
   * O backend já serializa; aqui é só para a interface não oferecer um botão
   * que seria recusado.
   */
  const run = useCallback(
    async (action: () => Promise<unknown>): Promise<Error | null> => {
      setBusy(true);
      try {
        await action();
        return null;
      } catch (err) {
        return err instanceof Error ? err : new Error(String(err));
      } finally {
        setBusy(false);
        void refreshEnvironment();
        void refreshCluster();
        void refreshProjects();
      }
    },
    [refreshEnvironment, refreshCluster, refreshProjects],
  );

  useEffect(() => {
    void refreshEnvironment();
    void refreshCluster();
    void refreshProjects();
    const timer = setInterval(() => void refreshCluster(), CLUSTER_REFRESH_MS);
    return () => clearInterval(timer);
  }, [refreshEnvironment, refreshCluster, refreshProjects]);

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
          {area === "ambiente" && <Setup config={cfg} checks={checks} busy={busy} run={run} />}
          {area === "diagnostico" && (
            <Doctor checks={checks} busy={busy} onRecheck={() => void refreshEnvironment()} run={run} />
          )}
          {area === "cluster" && <Cluster cluster={cluster} busy={busy} run={run} />}
          {area === "projetos" && (
            <Projects projects={projects} busy={busy} error={projectsError} run={run} />
          )}
        </main>

        <TerminalDrawer
          open={terminalOpen}
          onToggle={() => setTerminalOpen((v) => !v)}
          theme={theme}
        />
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
