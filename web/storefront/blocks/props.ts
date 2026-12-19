type Bag = Record<string, unknown>;

// Поле не того вида — значение по умолчанию: документ из будущей версии не ломает страницу.
export const str = (p: Bag, k: string, d = "") => (typeof p[k] === "string" ? (p[k] as string) : d);
export const num = (p: Bag, k: string, d: number) => (typeof p[k] === "number" ? (p[k] as number) : d);
export const bool = (p: Bag, k: string, d: boolean) => (typeof p[k] === "boolean" ? (p[k] as boolean) : d);
export const list = <T,>(p: Bag, k: string): T[] => (Array.isArray(p[k]) ? (p[k] as T[]) : []);

/** Абзацы текста; текст продавца выводится как текст, без HTML. */
export const paragraphs = (text: string) => text.split(/\n\s*\n/).filter((s) => s.trim());

/** Классы через пробел; пустые пропускаются. */
export const cx = (...names: (string | false | undefined)[]) => names.filter(Boolean).join(" ");

const decimal = new Intl.NumberFormat("ru-RU", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

/** Средняя оценка: «4,5». */
export const rating = (value: number) => decimal.format(value);
