import { Input } from "@larek/ui";
import { useEffect, useId, useState } from "react";
import { flushSync } from "react-dom";
import { currentCommands, type Command } from "../../shared/hooks/commands";
import { Modal } from "../../shared/ui/Modal/Modal";
import ui from "../../shared/ui/ui.module.css";
import s from "./CommandMenu.module.css";

/** Меню команд (⌘K): поиск по названию, ↑/↓ — выбор, Enter — выполнить, Esc — закрыть. */
export function CommandMenu({ onClose }: { onClose: () => void }) {
  const [all] = useState(currentCommands);
  const [q, setQ] = useState("");
  const [active, setActive] = useState(0);
  const id = useId();
  const list = all.filter((c) => c.label.toLowerCase().includes(q.trim().toLowerCase()));
  const at = Math.min(active, list.length - 1);
  useEffect(() => {
    document.getElementById(`${id}${at}`)?.scrollIntoView?.({ block: "nearest" }); // длинный список товаров
  }, [id, at]);

  /** Сначала окно закрывается (фокус возвращается на место), потом команда — она может сама перевести фокус. */
  function run(c?: Command) {
    if (!c) return;
    flushSync(onClose);
    c.run();
  }

  return (
    <Modal title="Команды" hideTitle className={s.menu} onClose={onClose}>
      <Input
        type="text"
        role="combobox"
        aria-label="Команда"
        aria-expanded="true"
        aria-controls={`${id}list`}
        aria-autocomplete="list"
        aria-activedescendant={at >= 0 ? `${id}${at}` : undefined}
        placeholder="Что сделать? Например, «опубликовать»"
        autoFocus
        value={q}
        onChange={(e) => {
          setQ(e.target.value);
          setActive(0);
        }}
        onKeyDown={(e) => {
          const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0;
          if (step && list.length) setActive((at + step + list.length) % list.length);
          else if (e.key === "Enter") run(list[at]);
          else return;
          e.preventDefault();
        }}
      />
      <ul role="listbox" id={`${id}list`} aria-label="Команды">
        {list.map((c, i) => (
          <li key={`${i}${c.label}`} id={`${id}${i}`} role="option" aria-selected={i === at} onClick={() => run(c)} onMouseMove={() => setActive(i)}>
            {c.label}
            {c.keys && <kbd>{c.keys}</kbd>}
          </li>
        ))}
      </ul>
      {list.length === 0 && <p className={ui.muted}>Ничего не найдено.</p>}
    </Modal>
  );
}
