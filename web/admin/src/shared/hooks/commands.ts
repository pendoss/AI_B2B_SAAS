import { useEffect } from "react";
import { useLatest } from "./latest";
import { createRegistry } from "./registry";

// Команды для меню ⌘K (как в Linear: любое действие — по названию с клавиатуры).
// Экран отдаёт не список, а функцию: меню берёт команды в момент открытия — со свежим состоянием
// (товары, несохранённые правки), и экрану не нужно перерегистрироваться на каждую правку.

export type Command = { label: string; group: string; keys?: string; run: () => void };

/** Группа команд и клавиш всего кабинета: в меню — после команд открытого раздела. */
export const CABINET = "Кабинет";

const registry = createRegistry<() => Command[]>();

/** Команды экрана; active = false — экран скрыт, его команд в меню нет. */
export function useCommands(get: () => Command[], active = true) {
  const latest = useLatest(get);
  useEffect(() => {
    if (active) return registry.add([() => latest.current()]);
  }, [active, latest]);
}

/** Все команды сейчас: сначала открытого раздела, затем общие. */
export function currentCommands(): Command[] {
  const all = registry.get().flatMap((get) => get());
  return [...all.filter((c) => c.group !== CABINET), ...all.filter((c) => c.group === CABINET)];
}
