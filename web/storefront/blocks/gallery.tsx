"use client";

import { useEffect, useRef, useState } from "react";
import s from "./gallery.module.css";
import { Photo } from "./photo";
import photo from "./photo.module.css";
import { bool, cx, list, str } from "./props";
import type { BlockProps, Image } from "./types";

export function ProductGallery({ block: { id, props, data }, ctx }: BlockProps) {
  const media = list<Image>(data, "media");
  if (media.length === 0) return <div className={cx(photo.none, s.strip)}>Нет фото</div>;
  return <Gallery media={media} priority={ctx.priorityBlock === id} zoom={bool(props, "zoom", true)} single={str(props, "layout") === "side"} />;
}

/** Лента фото товара: листается свайпом, прокруткой и кнопками «назад/вперёд»; счётчик — какое фото видно.
    single — на широкой странице по одному фото, а не по три. */
function Gallery({ media, priority, zoom, single }: { media: Image[]; priority: boolean; zoom: boolean; single: boolean }) {
  const ref = useRef<HTMLUListElement>(null);
  const [open, setOpen] = useState<number>();
  const [pos, setPos] = useState({ index: 0, start: true, end: media.length < 2 });

  // Шаг — одно фото с отступом: при нескольких фото в ряд лента сдвигается на одно.
  const step = (dir: 1 | -1) => {
    const ul = ref.current;
    const [a, b] = Array.from(ul?.children ?? []) as HTMLElement[];
    if (!ul || !a) return;
    const smooth = !window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    ul.scrollBy({ left: dir * (b ? b.offsetLeft - a.offsetLeft : ul.clientWidth), behavior: smooth ? "smooth" : "auto" });
  };

  // Видимое фото — ближайшее к левому краю ленты; в конце прокрутки — последнее.
  const onScroll = () => {
    const ul = ref.current;
    if (!ul) return;
    const list = Array.from(ul.children) as HTMLElement[];
    const end = ul.scrollLeft + ul.clientWidth >= ul.scrollWidth - 1;
    let index = 0;
    list.forEach((li, i) => Math.abs(li.offsetLeft - ul.scrollLeft) < Math.abs(list[index].offsetLeft - ul.scrollLeft) && (index = i));
    setPos({ index: end ? list.length - 1 : index, start: ul.scrollLeft <= 1, end });
  };

  // Все фото влезли (или лента изменила ширину) — кнопки по месту без прокрутки.
  useEffect(() => {
    onScroll();
    if (!ref.current || typeof ResizeObserver === "undefined") return; // jsdom
    const size = new ResizeObserver(onScroll);
    size.observe(ref.current);
    return () => size.disconnect();
  }, [media.length]); // eslint-disable-line react-hooks/exhaustive-deps

  const many = media.length > 1;
  return (
    <div className={cx(s.gallery, single && s.single)}>
      {/* tabIndex — прокручивать фото можно и с клавиатуры (стрелками), WCAG 2.1.1. */}
      <ul ref={ref} className={s.strip} aria-label="Фото товара" tabIndex={0} onScroll={many ? onScroll : undefined}>
        {media.map((m, i) => (
          <li key={m.src}>
            {zoom ? (
              <button type="button" className={s.zoomOpen} aria-label={`Увеличить фото ${i + 1} из ${media.length}`} onClick={() => setOpen(i)}>
                <Photo image={m} priority={i === 0 && priority} />
              </button>
            ) : (
              <Photo image={m} priority={i === 0 && priority} />
            )}
          </li>
        ))}
      </ul>
      {many && <Arrows index={pos.index} count={media.length} start={pos.start} end={pos.end} onStep={step} />}
      {open !== undefined && <Zoom media={media} index={open} onIndex={setOpen} onClose={() => setOpen(undefined)} />}
    </div>
  );
}

/** Кнопки листания и счётчик поверх фото; start и end — у края ленты кнопка прячется. */
function Arrows({ index, count, start, end, onStep }: { index: number; count: number; start?: boolean; end?: boolean; onStep: (dir: 1 | -1) => void }) {
  return (
    <>
      <button type="button" className={cx(s.round, s.prev)} aria-label="Предыдущее фото" disabled={start} onClick={() => onStep(-1)}>
        ‹
      </button>
      <button type="button" className={cx(s.round, s.next)} aria-label="Следующее фото" disabled={end} onClick={() => onStep(1)}>
        ›
      </button>
      <span className={s.count}>
        {index + 1} / {count}
      </span>
    </>
  );
}

/** Фото на весь экран: модальный <dialog> (Esc и фокус — силами браузера), листание кнопками и стрелками. */
function Zoom({ media, index, onIndex, onClose }: { media: Image[]; index: number; onIndex: (i: number) => void; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const d = ref.current;
    if (d && !d.open) (d.showModal ? d.showModal() : d.setAttribute("open", ""));
  }, []);
  const go = (dir: 1 | -1) => onIndex((index + dir + media.length) % media.length);
  const m = media[index];
  return (
    <dialog
      ref={ref}
      className={s.zoom}
      aria-label="Фото товара"
      onClose={onClose}
      onClick={(e) => (e.target === e.currentTarget || e.target instanceof HTMLImageElement) && onClose()} // клик по фото или фону — закрыть
      onKeyDown={(e) => (e.key === "ArrowRight" ? go(1) : e.key === "ArrowLeft" ? go(-1) : undefined)}
    >
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img src={m.src} alt={m.alt} />
      <button type="button" className={cx(s.round, s.close)} aria-label="Закрыть" onClick={onClose}>
        ×
      </button>
      {media.length > 1 && <Arrows index={index} count={media.length} onStep={go} />}
    </dialog>
  );
}
