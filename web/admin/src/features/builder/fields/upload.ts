import { useState } from "react";
import { adminApi, type MediaKind } from "../../../shared/api/admin";
import { request } from "../../../shared/hooks/optimistic";

// Загрузка своей картинки. До запроса — те же правила, что на сервере (размер, тип), чтобы
// продавец сразу видел причину; сервер всё равно проверяет содержимое по сигнатуре.

export const MAX_BYTES: Record<MediaKind, number> = { logo: 2 << 20, banner: 5 << 20 };
const TYPES = ["image/png", "image/jpeg", "image/webp"];

/** Что не так с файлом до загрузки, или undefined. */
export function checkImage(kind: MediaKind, f: { size: number; type: string }): string | undefined {
  if (!TYPES.includes(f.type)) return "Нужна картинка PNG, JPEG или WebP";
  if (f.size > MAX_BYTES[kind]) return `Файл больше ${MAX_BYTES[kind] >> 20} МБ`;
}

/** Загрузка: busy, error и upload → имя файла (или undefined при ошибке). */
export function useUpload(kind: MediaKind) {
  const [state, setState] = useState<{ busy: boolean; error?: string }>({ busy: false });
  async function upload(file: File): Promise<string | undefined> {
    const wrong = checkImage(kind, file);
    if (wrong) return void setState({ busy: false, error: wrong });
    setState({ busy: true });
    const res = await request(() => adminApi.uploadMedia(kind, file), {
      unauthorized: () => setState({ busy: false, error: "Сессия закончилась — войдите снова" }),
      error: (text) => setState({ busy: false, error: text }),
    }, "Не удалось загрузить картинку. Попробуйте ещё раз.");
    if (res) setState({ busy: false });
    return res?.file;
  }
  return { ...state, upload };
}
