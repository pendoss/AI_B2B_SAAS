import s from "./photo.module.css";
import type { Image } from "./types";

/** Фото товара: alt, пропорции 3:4 до загрузки; первая на странице грузится первой. */
export function Photo({ image, priority }: { image: Image; priority?: boolean }) {
  return (
    // Обычный <img>: фото на CDN WB, оптимизатор Next для них не настроен.
    // eslint-disable-next-line @next/next/no-img-element
    <img
      className={s.photo}
      src={image.src}
      alt={image.alt}
      width={image.w ?? 600}
      height={image.h ?? 800}
      loading={priority ? "eager" : "lazy"}
      {...(priority && { fetchPriority: "high" as const })}
    />
  );
}
