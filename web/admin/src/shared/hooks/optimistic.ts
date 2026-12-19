import { settle, type ApiResult } from "../api/admin";
import type { Problem } from "../api/client";
import { problemText } from "../api/errors";

export type RequestHandlers = { unauthorized: () => void; error: (text: string, problem?: Partial<Problem>) => void };

/**
 * Запрос с разбором ошибок: успех — данные; 401 — on.unauthorized; иначе on.error с текстом
 * для продавца и problem (в нём, например, errors по полям); сеть упала — как ошибка сервера.
 */
export async function request<T>(
  send: () => Promise<ApiResult<T>>,
  on: RequestHandlers,
  fallback = "Не удалось сохранить. Попробуйте ещё раз.",
): Promise<T | undefined> {
  const res = await settle(send());
  if (res.ok) return res.data;
  if (res.status === 401) on.unauthorized();
  else on.error(problemText(res.problem, fallback), res.problem);
}

/** Оптимистичная правка: apply сразу меняет экран и возвращает отмену; ошибка запроса — отмена. */
export async function optimistic<T>(
  apply: () => () => void,
  send: () => Promise<ApiResult<T>>,
  on: { unauthorized: () => void; error: (text: string) => void },
): Promise<T | undefined> {
  const undo = apply();
  return request(send, {
    unauthorized: () => (undo(), on.unauthorized()),
    error: (text) => (undo(), on.error(text)),
  });
}
