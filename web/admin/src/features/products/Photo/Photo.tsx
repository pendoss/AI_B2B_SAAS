import { useState } from "react";
import { cx } from "../../../../blocks/props";
import s from "./Photo.module.css";

type Props = {
  src?: string;
  alt: string;
  className?: string;
  loading?: "lazy" | "eager";
  /** миниатюра: вместо текста — значок, полный текст — в подсказке */
  compact?: boolean;
};

/**
 * Фото товара с заглушками: нет ссылки — «Нет фото», ссылка не открылась — «Не удалось
 * загрузить фото» (вместо значка битой картинки). Заглушка того же размера, что фото.
 */
export function Photo(props: Props) {
  // key: новая ссылка — новая попытка, ошибка прошлой ссылки не наследуется
  return <PhotoInner key={props.src ?? ""} {...props} />;
}

function PhotoInner({ src, alt, className, loading, compact }: Props) {
  const [failed, setFailed] = useState(false);
  if (!src || failed) {
    const text = src ? "Не удалось загрузить фото" : "Нет фото";
    return (
      <div className={cx(s.photo, s.stub, src && s.failed, compact && s.compact, className)} role="img" aria-label={text} title={text}>
        {compact ? (src ? "!" : "—") : text}
      </div>
    );
  }
  return <img src={src} alt={alt} loading={loading} className={cx(s.photo, compact && s.compact, className)} onError={() => setFailed(true)} />;
}
