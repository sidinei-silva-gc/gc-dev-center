export type Status = "rodando" | "parcial" | "parado" | "desconhecido";

/**
 * Marca de estado.
 *
 * A forma carrega a informação junto com a cor: preenchido é estado conhecido,
 * contornado é desconhecido. Quem não distingue as cores ainda lê a diferença.
 *
 * Parado é cinza. A maioria dos projetos está parada na maior parte do tempo e
 * isso é normal — pintar de vermelho ensinaria o dev a ignorar a cor.
 */
const marks: Record<Status, { color: string; filled: boolean }> = {
  rodando: { color: "var(--color-up)", filled: true },
  parcial: { color: "var(--color-partial)", filled: true },
  parado: { color: "var(--color-down)", filled: true },
  desconhecido: { color: "var(--color-faint)", filled: false },
};

export function StatusMark({ status, size = 8 }: { status: Status; size?: number }) {
  const mark = marks[status] ?? marks.desconhecido;

  return (
    <span
      aria-hidden="true"
      style={{
        width: size,
        height: size,
        borderRadius: 999,
        background: mark.filled ? mark.color : "transparent",
        border: mark.filled ? "none" : `1.5px solid ${mark.color}`,
        flexShrink: 0,
      }}
    />
  );
}

export function StatusLabel({ status }: { status: Status }) {
  const mark = marks[status] ?? marks.desconhecido;

  return (
    <span className="inline-flex items-center gap-1.5" style={{ color: mark.color }}>
      <StatusMark status={status} />
      {status}
    </span>
  );
}
