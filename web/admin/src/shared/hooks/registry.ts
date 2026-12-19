import { useSyncExternalStore } from "react";

/**
 * Общий список, в который экраны добавляют записи, пока видны: горячие клавиши, команды ⌘K,
 * подписчики на изменения витрины. add возвращает удаление — его отдают из useEffect.
 */
export function createRegistry<T>() {
  let items: T[] = [];
  const listeners = new Set<() => void>();
  const emit = () => listeners.forEach((l) => l());
  const subscribe = (l: () => void) => (listeners.add(l), () => void listeners.delete(l));
  return {
    add(list: T[]) {
      items = [...items, ...list];
      emit();
      return () => {
        items = items.filter((x) => !list.includes(x));
        emit();
      };
    },
    get: () => items,
    useItems: () => useSyncExternalStore(subscribe, () => items),
  };
}
