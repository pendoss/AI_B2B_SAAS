import { useLayoutEffect, useRef } from "react";

/**
 * Последнее значение для колбэков и эффектов, которые не должны перезапускаться из-за него
 * (например, новая функция onUnauthorized у родителя). Ref обновляется после рендера,
 * а не во время него: рендер остаётся чистым.
 */
export function useLatest<T>(value: T) {
  const ref = useRef(value);
  useLayoutEffect(() => {
    ref.current = value;
  });
  return ref;
}
