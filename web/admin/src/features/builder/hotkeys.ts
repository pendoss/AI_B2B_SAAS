import type { Command } from "../../shared/hooks/commands";
import { MOD, type Hotkey } from "../../shared/hooks/hotkeys";

// Клавиатура конструктора: горячие клавиши, команды меню ⌘K и фокус после правок с клавиатуры.

const g = "Конструктор";

type BuilderKeys = { save: () => void; undo: () => void; deselect: () => void; move: (d: number) => void; remove: () => void };

/** Горячие клавиши конструктора; действия берутся в момент нажатия — из свежего состояния. */
export function builderHotkeys(actions: () => BuilderKeys): Hotkey[] {
  return [
    { code: "KeyS", mod: true, inField: true, keys: `${MOD}S`, label: "Сохранить страницу", group: g, run: () => actions().save() },
    { code: "KeyZ", mod: true, keys: `${MOD}Z`, label: "Отменить последнюю правку", group: g, run: () => actions().undo() },
    { code: "ArrowUp", alt: true, keys: "Alt+↑", label: "Переместить выбранный блок выше", group: g, run: () => actions().move(-1) },
    { code: "ArrowDown", alt: true, keys: "Alt+↓", label: "Переместить выбранный блок ниже", group: g, run: () => actions().move(1) },
    { code: "Delete", keys: "Delete / Backspace", label: "Удалить выбранный блок", group: g, run: () => actions().remove() },
    { code: "Backspace", keys: "", label: "", group: g, hidden: true, run: () => actions().remove() },
    { code: "Escape", keys: "Esc", label: "Снять выбор блока", group: g, run: () => actions().deselect() },
  ];
}

/** Команды меню ⌘K: только то, что сейчас можно сделать. */
export function builderCommands(a: { canSave: boolean; canPublish: boolean; save: () => void; publish: () => void }): Command[] {
  return [
    ...(a.canSave ? [{ label: "Сохранить страницу", group: g, keys: `${MOD}S`, run: a.save }] : []),
    ...(a.canPublish ? [{ label: "Опубликовать витрину", group: g, run: a.publish }] : []),
  ];
}

/** Фокус на подпись блока после перерисовки; без блока — на холст. */
export function focusBlock(id?: string) {
  requestAnimationFrame(() => document.getElementById(id ? `label-${id}` : "canvas")?.focus());
}
