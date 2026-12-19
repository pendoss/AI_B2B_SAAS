// Видимость товаров на витрине — чистые функции над списком: их проверяют тесты,
// а хуки только применяют результат и откатывают его при ошибке.

type Item = { id: string; status: string; visible: boolean };

/** Архивный товар (снят с продажи на WB) на витрину не попадает. */
export const archived = (p: { status: string }) => p.status === "archived";

/** Список с новой отметкой у товаров ids (без ids — у всех); архивные не показываются. */
export function withVisible<T extends Item>(items: T[], visible: boolean, ids?: string[]): T[] {
  return items.map((p) => ((!ids || ids.includes(p.id)) && !(visible && archived(p)) ? { ...p, visible } : p));
}

/** Отметки, которые изменит withVisible, — чтобы откатить их, не трогая остальные. */
export function before<T extends Item>(items: T[], visible: boolean, ids?: string[]): Record<string, boolean> {
  return Object.fromEntries(withVisible(items, visible, ids).flatMap((p, i) => (p === items[i] ? [] : [[p.id, items[i].visible]])));
}

/** Вернуть отметки из before. */
export function restore<T extends Item>(items: T[], prev: Record<string, boolean>): T[] {
  return items.map((p) => (p.id in prev ? { ...p, visible: prev[p.id] } : p));
}
