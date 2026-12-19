import type { Problem } from "./client";

// Тексты для продавца: без устройства сервиса, с понятным действием.
export function loginErrorMessage(status: number, problem?: Partial<Problem>): string {
  switch (status) {
    case 400:
      return "Это не похоже на токен WB. Скопируйте его целиком из кабинета продавца: Профиль → Интеграции по API.";
    case 422:
      return problemText(problem, "Токен не подходит. Нужны категории «Контент» и «Вопросы и отзывы».");
    case 429:
      return "Слишком много попыток входа. Подождите минуту и попробуйте снова.";
    case 502:
    case 503:
    case 504:
      return "Wildberries не ответил на проверку токена. Попробуйте через пару минут.";
    case 501:
      return "Вход пока недоступен.";
    default:
      return "Не удалось войти. Попробуйте ещё раз через минуту.";
  }
}

export function syncStatusText(run?: { status: string; added: number; updated: number; failed: number }): string {
  if (!run) return "Импорт ещё не запускался";
  if (run.status === "running") return "Загружаем карточки с Wildberries…";
  if (run.status === "failed") return "Импорт прервался. Ранее загруженные товары сохранены.";
  const parts = [`добавлено ${run.added}`, `обновлено ${run.updated}`];
  if (run.failed > 0) parts.push(`с ошибками ${run.failed}`);
  return `Импорт завершён: ${parts.join(", ")}`;
}

/** Загрузка отзывов: WB отдаёт их частями, между запросами — пауза до четверти часа. */
export function reviewsStatusText(run?: { status: string; added: number; updated: number; nextAt?: string }): string {
  if (!run) return "Отзывы ещё не загружались";
  if (run.status === "failed") return "Отзывы не обновились. Ранее загруженные сохранены.";
  if (run.status === "done") return `Отзывы загружены: добавлено ${run.added}, обновлено ${run.updated}`;
  if (!run.nextAt) return "Загружаем отзывы с Wildberries…";
  const time = new Date(run.nextAt).toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit" });
  return `Отзывы загружаются частями, добавлено ${run.added}. Wildberries разрешит продолжить в ${time}.`;
}

/** Текст ошибки из ответа сервера: detail, затем title, затем общий. */
export function problemText(problem: Partial<Problem> | undefined, fallback: string): string {
  return problem?.detail || problem?.title || fallback;
}
