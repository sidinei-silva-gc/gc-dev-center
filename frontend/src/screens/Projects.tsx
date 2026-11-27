import { useMemo, useState } from "react";
import { Button, Panel, Screen } from "../components/Screen";
import { StatusMark, type Status } from "../components/StatusMark";
import { CloneProject, StartProject, StopProject } from "../../wailsjs/go/main/App";
import type { gcstack } from "../../wailsjs/go/models";

type Project = gcstack.ProjectView;

const groupTitles: Record<string, string> = {
  servicos: "Serviços",
  plataforma: "Plataforma",
  stacks: "Stacks",
};

const groupLeads: Record<string, string> = {
  servicos: "Os repositórios de aplicação do dia a dia.",
  plataforma: "Bancos, filas e o que mais o ambiente precisa por baixo.",
  stacks: "Conjuntos que sobem vários projetos de uma vez.",
};

const order = ["servicos", "plataforma", "stacks"];

type Props = {
  projects: Project[];
  busy: boolean;
  error: string | null;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
};

export function Projects({ projects, busy, error, run }: Props) {
  const [query, setQuery] = useState("");

  const groups = useMemo(() => groupProjects(projects, query), [projects, query]);
  const total = projects.length;

  if (error) {
    return (
      <Screen title="Projetos" lead="O catálogo não pôde ser lido.">
        <Panel>
          <p className="p-5 text-sm text-muted">
            {error} Configure o caminho do GC Stack em Ambiente.
          </p>
        </Panel>
      </Screen>
    );
  }

  return (
    <Screen
      title="Projetos"
      lead={`${total} ${total === 1 ? "projeto" : "projetos"} no GC Stack, agrupados por origem.`}
      actions={
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Filtrar por nome"
          aria-label="Filtrar projetos por nome"
          className="w-56 rounded-panel border border-line bg-surface px-3 py-1.5 text-sm placeholder:text-faint"
        />
      }
    >
      <div className="space-y-7">
        <CloneByName busy={busy} run={run} />
        {order.map((group) => {
          const items = groups[group];
          if (!items?.length) return null;

          return (
            <section key={group}>
              <h2 className="text-sm font-semibold">{groupTitles[group] ?? group}</h2>
              <p className="mb-2 text-xs text-faint">{groupLeads[group]}</p>
              <Panel>
                <ul className="divide-y divide-line">
                  {items.map((project) => (
                    <Row key={project.id} project={project} busy={busy} run={run} />
                  ))}
                </ul>
              </Panel>
            </section>
          );
        })}

        {Object.values(groups).every((items) => !items.length) && (
          <p className="text-sm text-muted">Nenhum projeto com “{query}” no nome.</p>
        )}
      </div>
    </Screen>
  );
}

function Row({
  project,
  busy,
  run,
}: {
  project: Project;
  busy: boolean;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
}) {
  const nested = Boolean(project.parent);
  const status = project.status as Status;

  if (!project.cloned) {
    return (
      <li className="flex items-center gap-3 px-4 py-2.5 opacity-60">
        <StatusMark status="desconhecido" />
        <span className="flex-1 text-sm">{project.name}</span>
        <span className="text-xs text-faint">clone incompleto</span>
        <Button onClick={() => void run(() => CloneProject(project.name))} disabled={busy}>
          Clonar
        </Button>
      </li>
    );
  }

  // Com o estado desconhecido as duas ações ficam disponíveis: esconder "Descer"
  // deixaria um projeto que o app subiu só podendo ser derrubado pelo terminal.
  const canStart = status !== "rodando";
  const canStop = status !== "parado";

  return (
    <li className={`px-4 py-2.5 ${nested ? "pl-10" : ""}`}>
      <div className="flex items-center gap-3">
        <StatusMark status={status} />
        <span className="flex-1 truncate text-sm">{project.name}</span>

        {project.invalid && (
          <span className="text-xs text-alert" title="O arquivo .stack não pôde ser lido">
            .stack ilegível
          </span>
        )}

        <span className="w-24 text-right text-xs text-muted">{status}</span>

        <div className="flex w-40 justify-end gap-2">
          {canStop && (
            <Button onClick={() => void run(() => StopProject(project.id))} disabled={busy}>
              Descer
            </Button>
          )}
          {canStart && (
            <Button
              variant="primary"
              onClick={() => void run(() => StartProject(project.id))}
              disabled={busy || project.invalid}
            >
              Subir
            </Button>
          )}
        </div>
      </div>

      <Detail project={project} status={status} />
    </li>
  );
}

/**
 * Clonar um projeto pelo nome.
 *
 * O gc-stack não tem catálogo de projetos não clonados — ele enumera os
 * diretórios que existem. Um projeto que você nunca clonou não está lá para ser
 * listado, então a única forma é digitar o nome.
 */
function CloneByName({
  busy,
  run,
}: {
  busy: boolean;
  run: (action: () => Promise<unknown>) => Promise<Error | null>;
}) {
  const [name, setName] = useState("");

  const submit = () => {
    if (!name.trim()) return;
    void run(() => CloneProject(name)).then(() => setName(""));
  };

  return (
    <form
      className="flex items-center gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
    >
      <input
        value={name}
        onChange={(e) => setName(e.target.value)}
        placeholder="nome-do-repositorio"
        aria-label="Nome do projeto a clonar"
        className="w-64 rounded-panel border border-line bg-surface px-3 py-1.5 text-sm placeholder:text-faint"
      />
      <Button onClick={submit} disabled={busy || !name.trim()}>
        Clonar projeto
      </Button>
      <span className="text-xs text-faint">
        Projetos ainda não clonados não aparecem na lista; o GC Stack só conhece o que já
        está em disco.
      </span>
    </form>
  );
}

function Detail({ project, status }: { project: Project; status: Status }) {
  const deps = project.dependencies ?? [];
  const releases = project.releases ?? [];

  return (
    <div className="mt-1 flex flex-wrap gap-x-6 gap-y-1 pl-5 text-xs text-faint">
      {deps.length > 0 && (
        <span>
          Depende de <span className="font-mono text-muted">{deps.join(", ")}</span>
        </span>
      )}

      {releases.length > 0 && (
        <span>
          {releases.length === 1 ? "Instala" : `Instala ${releases.length}:`}{" "}
          <span className="font-mono text-muted">{releases.join(", ")}</span>
        </span>
      )}

      {status === "desconhecido" && project.group !== "stacks" && (
        <span>
          O <span className="font-mono">.stack</span> não declara releases via{" "}
          <span className="font-mono">gc deployer</span>, então não há como saber o estado.
        </span>
      )}
    </div>
  );
}

/**
 * Agrupa por origem e aninha subprojetos logo abaixo do pai, para que
 * mysql/mcp não apareça solto no meio da lista alfabética.
 */
function groupProjects(projects: Project[], query: string) {
  const term = query.trim().toLowerCase();
  const matches = (p: Project) => !term || p.id.toLowerCase().includes(term);

  const groups: Record<string, Project[]> = { servicos: [], plataforma: [], stacks: [] };
  const children = new Map<string, Project[]>();

  for (const project of projects) {
    if (!project.parent) continue;
    const list = children.get(project.parent) ?? [];
    list.push(project);
    children.set(project.parent, list);
  }

  for (const project of projects) {
    if (project.parent) continue;

    const kids = (children.get(project.id) ?? []).filter(matches);
    if (!matches(project) && kids.length === 0) continue;

    const bucket = groups[project.group] ?? (groups[project.group] = []);
    bucket.push(project, ...kids);
  }

  return groups;
}
