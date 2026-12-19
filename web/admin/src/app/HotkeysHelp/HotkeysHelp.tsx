import { Input } from "@larek/ui";
import { useState } from "react";
import { useRegisteredHotkeys } from "../../shared/hooks/hotkeys";
import { Modal } from "../../shared/ui/Modal/Modal";
import ui from "../../shared/ui/ui.module.css";
import s from "./HotkeysHelp.module.css";

/** Окно «Горячие клавиши» (открывается «?»): сочетания открытого раздела, с поиском; Esc — закрыть. */
export function HotkeysHelp({ onClose }: { onClose: () => void }) {
  const [q, setQ] = useState("");
  const keys = useRegisteredHotkeys().filter((k) => (k.label + k.group).toLowerCase().includes(q.trim().toLowerCase()));
  const groups = [...new Set(keys.map((k) => k.group))];

  return (
    <Modal title="Горячие клавиши" className={s.hotkeys} onClose={onClose}>
      <Input type="search" autoFocus value={q} onChange={(e) => setQ(e.target.value)} placeholder="Найти действие" aria-label="Найти действие" />
      {groups.map((g) => (
        <section key={g} aria-label={g}>
          <h3>{g}</h3>
          <dl>
            {keys
              .filter((k) => k.group === g)
              .map((k) => (
                <div key={k.label}>
                  <dt>{k.label}</dt>
                  <dd>
                    <kbd>{k.keys}</kbd>
                  </dd>
                </div>
              ))}
          </dl>
        </section>
      ))}
      {keys.length === 0 && <p className={ui.muted}>Ничего не найдено.</p>}
    </Modal>
  );
}
