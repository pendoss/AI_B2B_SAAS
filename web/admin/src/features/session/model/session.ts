import type { Me } from "../../../shared/api/client";
import type { ApiResult } from "../../../shared/api/admin";

// Состояния кабинета и переходы между ними (паттерн «Состояние»): какой экран
// показывать, решает одна чистая функция, а не колбэки, разбросанные по компонентам.

export type SessionState =
  | { kind: "loading" } //    ждём GET /v1/me
  | { kind: "anonymous" } //  форма входа
  | { kind: "signed-in"; me: Me } // кабинет
  | { kind: "error" }; //     сервис недоступен

export type SessionEvent =
  | { type: "checked"; result: ApiResult<Me> } // ответ на GET /v1/me
  | { type: "check-failed" } //                  сеть упала
  | { type: "signed-in"; me: Me }
  | { type: "signed-out" };

export const initialSession: SessionState = { kind: "loading" };

export function sessionReducer(state: SessionState, event: SessionEvent): SessionState {
  switch (event.type) {
    case "checked":
      if (state.kind !== "loading") return state; // поздний ответ после входа или выхода не перебивает их
      if (event.result.ok) return { kind: "signed-in", me: event.result.data };
      return event.result.status === 401 ? { kind: "anonymous" } : { kind: "error" };
    case "check-failed":
      return state.kind === "loading" ? { kind: "error" } : state;
    case "signed-in":
      return { kind: "signed-in", me: event.me };
    case "signed-out":
      return { kind: "anonymous" };
  }
}

/** За сколько минут до конца сессии напоминать; 0 — закончилась. */
const STAGES = [0, 15, 30, 60] as const;
export type SessionStage = (typeof STAGES)[number];

// Запас: время проверяется раз в 10 секунд, а окно входа должно открыться до первого ответа 401.
const MARGIN = 15_000;

/** Какое напоминание пора показать; undefined — до конца сессии больше часа. */
export function sessionStage(expiresAt: string, now: number): SessionStage | undefined {
  const left = Date.parse(expiresAt) - now;
  return STAGES.find((minutes) => left <= minutes * 60_000 + MARGIN);
}
