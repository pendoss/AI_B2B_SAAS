import { useLayoutEffect, useRef, useState } from "react";

/** Во сколько раз уменьшить содержимое шириной width, чтобы влезло в ref; больше 1 не бывает. */
export function useFit(width: number) {
  const ref = useRef<HTMLDivElement>(null);
  const [room, setRoom] = useState(0);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || typeof ResizeObserver === "undefined") return; // jsdom
    const measure = () => setRoom(el.clientWidth);
    measure();
    const size = new ResizeObserver(measure);
    size.observe(el);
    return () => size.disconnect();
  }, []);
  return { ref, zoom: room ? Math.min(1, room / width) : 1 }; // 0 — раздел скрыт или ещё не измерен
}
