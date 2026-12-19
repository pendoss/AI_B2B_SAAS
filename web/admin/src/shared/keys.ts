/** Ключи для списков без id: само значение, повторы — с номером. */
export function keyed<T>(items: T[], name: (x: T) => string): [string, T][] {
  const seen = new Map<string, number>();
  return items.map((x) => {
    const k = name(x);
    const n = (seen.get(k) ?? 0) + 1;
    seen.set(k, n);
    return [n > 1 ? `${k}#${n}` : k, x];
  });
}
