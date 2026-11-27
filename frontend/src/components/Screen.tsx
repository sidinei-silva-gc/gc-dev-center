import type { ReactNode } from "react";

export function Screen({
  title,
  lead,
  actions,
  children,
}: {
  title: string;
  lead?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="px-8 py-7">
      <header className="mb-6 flex items-start justify-between gap-6">
        <div className="max-w-[60ch]">
          <h1 className="text-lg font-semibold tracking-tight">{title}</h1>
          {lead && <p className="mt-1 text-sm text-muted">{lead}</p>}
        </div>
        {actions && <div className="flex shrink-0 items-center gap-2">{actions}</div>}
      </header>
      {children}
    </div>
  );
}

type ButtonProps = {
  children: ReactNode;
  onClick: () => void;
  variant?: "primary" | "quiet" | "danger";
  disabled?: boolean;
};

export function Button({ children, onClick, variant = "quiet", disabled }: ButtonProps) {
  const styles = {
    primary: "bg-up text-white hover:opacity-90",
    quiet: "border border-line text-ink hover:bg-raised",
    danger: "border border-alert text-alert hover:bg-alert/10",
  }[variant];

  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className={`rounded-panel px-3 py-1.5 text-sm font-medium transition-opacity disabled:cursor-not-allowed disabled:opacity-45 ${styles}`}
    >
      {children}
    </button>
  );
}

export function Panel({ children }: { children: ReactNode }) {
  return (
    <section className="rounded-panel border border-line bg-surface">{children}</section>
  );
}
