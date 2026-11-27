import { useEffect, useRef } from "react";
import { Terminal as Xterm } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { SendInput } from "../../wailsjs/go/main/App";
import type { Theme } from "../hooks/useTheme";

type Line = { text: string; done: boolean; exitCode: number };

const palette = {
  light: { background: "#ffffff", foreground: "#16191d", cursor: "#0e7c66" },
  dark: { background: "#171b1f", foreground: "#e6eaed", cursor: "#3fb094" },
};

/**
 * Painel de terminal do app.
 *
 * O backend roda os comandos num pseudoterminal, então a saída chega com as
 * sequências ANSI do `gc` intactas — spinner, cores e barras de progresso. O
 * xterm as interpreta como qualquer terminal faria.
 *
 * O que o dev digita aqui volta para o processo. É assim que a senha do sudo
 * chega ao setup sem o app guardá-la em lugar nenhum.
 */
export function Terminal({ theme }: { theme: Theme }) {
  const host = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!host.current) return;

    const term = new Xterm({
      fontFamily: '"IBM Plex Mono", ui-monospace, monospace',
      fontSize: 12.5,
      lineHeight: 1.45,
      convertEol: true,
      cursorBlink: false,
      theme: palette[theme],
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(host.current);
    fit.fit();

    term.onData((data) => {
      void SendInput(data);
    });

    const stopLines = EventsOn("terminal:line", (line: Line) => {
      if (line.done) {
        const verdict =
          line.exitCode === 0
            ? "\u001b[32m✓ concluído\u001b[0m"
            : `\u001b[31m✗ encerrado com código ${line.exitCode}\u001b[0m`;
        term.writeln(`\r\n${verdict}\r\n`);
        return;
      }
      term.writeln(line.text);
    });

    const observer = new ResizeObserver(() => {
      try {
        fit.fit();
      } catch {
        // O painel pode estar recolhido; o próximo resize acerta.
      }
    });
    observer.observe(host.current);

    return () => {
      stopLines();
      observer.disconnect();
      term.dispose();
    };
  }, [theme]);

  return <div ref={host} className="h-full w-full px-3 py-2" />;
}
