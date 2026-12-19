import type { Block, BlockType } from "../../../shared/api/client";
import { registry, type PageKind } from "./registry";

// Правки страницы — чистые функции над списком блоков: их легко проверить тестами,
// а экран только вызывает их и хранит результат.

export const MAX_BLOCKS = 30;

/** Можно ли добавить блок такого типа; иначе — почему нельзя (для подсказки). */
export function canAdd(blocks: Block[], type: BlockType, page: PageKind): { ok: true } | { ok: false; reason: string } {
  const spec = registry[type];
  if (spec.pages && !spec.pages.includes(page)) return { ok: false, reason: "Не для этой страницы" };
  if (blocks.length >= MAX_BLOCKS) return { ok: false, reason: `На странице уже ${MAX_BLOCKS} блоков` };
  if (spec.max && blocks.filter((b) => b.type === type).length >= spec.max) return { ok: false, reason: "Уже есть на странице" };
  return { ok: true };
}

/** Можно ли удалить блок: обязательный для страницы — нельзя. */
export function canRemove(block: Block, page: PageKind): boolean {
  return registry[block.type].requiredOn !== page;
}

/** Свободный id по типу: banner, banner-2, … (подходит под ^[a-z0-9_-]{1,32}$). */
export function newId(blocks: Block[], type: BlockType): string {
  const base = type.replace(/_/g, "-");
  const taken = new Set(blocks.map((b) => b.id));
  if (!taken.has(base)) return base;
  for (let i = 2; ; i++) if (!taken.has(`${base}-${i}`)) return `${base}-${i}`;
}

/** Вставить новый блок на позицию at (0 — в начало, length — в конец). */
export function addBlock(blocks: Block[], type: BlockType, at: number, page: PageKind): { blocks: Block[]; id: string } {
  const id = newId(blocks, type);
  const block: Block = { id, type, v: 1, props: registry[type].defaults(page) };
  const i = Math.max(0, Math.min(at, blocks.length));
  return { blocks: [...blocks.slice(0, i), block, ...blocks.slice(i)], id };
}

/**
 * Переставить блок id на место перед позицией at в исходном списке
 * (at = length — в конец). Так работают и перетаскивание на разделитель, и кнопки ↑ ↓.
 */
export function moveBlock(blocks: Block[], id: string, at: number): Block[] {
  const from = blocks.findIndex((b) => b.id === id);
  if (from < 0) return blocks;
  const to = at > from ? at - 1 : at;
  if (to === from) return blocks;
  const rest = blocks.filter((b) => b.id !== id);
  return [...rest.slice(0, to), blocks[from], ...rest.slice(to)];
}

/** Куда встаёт новый блок без явного места: после выбранного; если ничего не выбрано — перед подвалом. */
export function insertionPoint(blocks: Block[], selectedId?: string): number {
  const sel = blocks.findIndex((b) => b.id === selectedId);
  if (sel >= 0) return sel + 1;
  const footer = blocks.findIndex((b) => b.type === "footer");
  return footer >= 0 ? footer : blocks.length;
}

/**
 * Позиция для moveBlock, чтобы сдвинуть выбранный блок на шаг (d = -1 — выше, 1 — ниже);
 * undefined — ничего не выбрано или блок уже у края.
 */
export function moveTarget(blocks: Block[], selectedId: string | undefined, d: number): number | undefined {
  const i = blocks.findIndex((b) => b.id === selectedId);
  if (i < 0 || i + d < 0 || i + d >= blocks.length) return undefined;
  return d < 0 ? i - 1 : i + 2;
}

export function removeBlock(blocks: Block[], id: string): Block[] {
  return blocks.filter((b) => b.id !== id);
}

/** Поменять поле props; undefined — убрать поле (рендерер возьмёт значение по умолчанию). */
export function setProp(blocks: Block[], id: string, key: string, value: unknown): Block[] {
  return blocks.map((b) => {
    if (b.id !== id) return b;
    const props = { ...b.props };
    if (value === undefined) delete props[key];
    else props[key] = value;
    return { ...b, props };
  });
}

/** Есть ли несохранённые правки: сравнение документов, а не флаг — «вернул как было» = сохранено. */
export function isDirty(saved: Block[], draft: Block[]): boolean {
  return !sameJson(saved, draft);
}

/**
 * Одинаковы ли два значения как JSON, без учёта порядка ключей в объектах. Сервер хранит
 * блоки в jsonb и отдаёт ключи в своём порядке, а у блока из конструктора порядок другой:
 * простое сравнение JSON.stringify считало сохранённый блок изменённым.
 */
export function sameJson(a: unknown, b: unknown): boolean {
  return JSON.stringify(sortKeys(a)) === JSON.stringify(sortKeys(b));
}

function sortKeys(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(sortKeys);
  if (value === null || typeof value !== "object") return value;
  const obj = value as Record<string, unknown>;
  return Object.fromEntries(Object.keys(obj).sort().map((k) => [k, sortKeys(obj[k])]));
}

/** Что изменилось в составе или порядке блоков — для объявления читалке экрана; правка полей — "". */
export function describeChange(before: Block[], after: Block[], id?: string): string {
  const title = (b: Block) => `«${registry[b.type].title}»`;
  const added = after.find((b) => !before.some((x) => x.id === b.id));
  if (added) return `${title(added)} добавлен: место ${after.indexOf(added) + 1} из ${after.length}`;
  const removed = before.find((b) => !after.some((x) => x.id === b.id));
  if (removed) return `${title(removed)} удалён`;
  const i = after.findIndex((b) => b.id === id);
  return i >= 0 && before[i]?.id !== id ? `${title(after[i])}: место ${i + 1} из ${after.length}` : "";
}

/** Куда может вести ссылка блока self: другие блоки страницы, [id, подпись]; одинаковые — с id. */
export function scrollTargets(blocks: Block[], self: string): [string, string][] {
  const others = blocks.filter((b) => b.id !== self);
  return others.map((b) => {
    const twin = others.some((x) => x !== b && x.type === b.type);
    return [b.id, `К блоку: ${registry[b.type].title}${twin ? ` (${b.id})` : ""}`];
  });
}
