import { useEffect } from "react";
import { useLatest } from "./latest";
import { createRegistry } from "./registry";

// Горячие клавиши (как в Linear: частые действия — с клавиатуры, «?» — список всех).
// Клавиша — по e.code (физическая), поэтому ⌘S работает и в русской раскладке.
// Активные сочетания — в общем реестре: из него строится окно «?».

export type Hotkey = {
  code: string; // KeyS, Slash, ArrowUp, Delete…
  mod?: boolean; // ⌘ на Mac, Ctrl в остальных системах
  alt?: boolean;
  shift?: boolean;
  char?: string; // символ («?», «/»): совпадает по e.key в любой раскладке — в русской «?» это Shift+7
  inField?: boolean; // срабатывает и при вводе текста
  label: string; // что делает — для окна «?»
  group: string; // раздел кабинета
  keys: string; // как показать: «⌘S», «Alt+↑»
  hidden?: boolean; // второе сочетание того же действия — в «?» не показывается
  run: () => void;
};

export const isMac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform);
export const MOD = isMac ? "⌘" : "Ctrl+";

/** Физическая клавиша; без e.code (экранная клавиатура, вспомогательные программы) — по e.key. */
export function keyCode(e: Pick<KeyboardEvent, "code" | "key">): string {
  if (e.code) return e.code;
  if (e.key === "/" || e.key === "?") return "Slash";
  return /^[a-z]$/i.test(e.key) ? `Key${e.key.toUpperCase()}` : e.key;
}

/** Подходит ли нажатие к сочетанию; при вводе текста — только сочетания с inField. */
export function matches(e: Pick<KeyboardEvent, "code" | "key" | "metaKey" | "ctrlKey" | "altKey" | "shiftKey">, h: Hotkey, typing: boolean): boolean {
  const mod = isMac ? e.metaKey : e.ctrlKey;
  const key = (h.char !== undefined && e.key === h.char) || (keyCode(e) === h.code && e.shiftKey === !!h.shift);
  return key && mod === !!h.mod && e.altKey === !!h.alt && (!typing || !!h.inField);
}

/** Ввод текста или выбор в списке и меню кита: клавиши достаются полю. */
const typingIn = (el: EventTarget | null) =>
  el instanceof HTMLElement && (el.isContentEditable || !!el.closest("input, textarea, select, [role=combobox], [role=listbox], [role=menu]"));

const registry = createRegistry<Hotkey>();

/** Сочетания экрана; active = false — экран скрыт, клавиши не работают и не показываются в «?». */
export function useHotkeys(list: Hotkey[], active = true) {
  const latest = useLatest(list);
  useEffect(() => {
    if (!active) return;
    const remove = registry.add(latest.current);
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return; // уже обработано: Esc закрыл окно, меню или список
      const h = latest.current.find((k) => matches(e, k, typingIn(e.target)));
      if (!h) return;
      e.preventDefault();
      h.run();
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      remove();
    };
  }, [active, latest]);
}

/** Активные сочетания — для окна «?»; второе сочетание того же действия скрыто. */
export function useRegisteredHotkeys(): Hotkey[] {
  return registry.useItems().filter((k) => !k.hidden);
}
