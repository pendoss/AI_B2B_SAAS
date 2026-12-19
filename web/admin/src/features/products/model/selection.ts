// Выбор товаров в списке для действий сразу над несколькими — чистые функции, как visibility.ts.

/** Выбранные id и якорь — последний отмеченный, от него Shift+клик отмечает отрезок. */
export type Selection = { ids: string[]; anchor?: string };

export const noSelection: Selection = { ids: [] };

/** Отметить товар или снять отметку; range (Shift) — то же для всех от якоря до него в порядке списка. */
export function pick(s: Selection, order: string[], id: string, range: boolean): Selection {
  const on = !s.ids.includes(id);
  const [from, to] = [range && s.anchor ? order.indexOf(s.anchor) : -1, order.indexOf(id)];
  const span = from < 0 ? [id] : order.slice(Math.min(from, to), Math.max(from, to) + 1);
  return { ids: on ? [...new Set([...s.ids, ...span])] : s.ids.filter((x) => !span.includes(x)), anchor: id };
}
