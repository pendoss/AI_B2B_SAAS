import { describe, expect, it } from "vitest";
import type { Me } from "../../../shared/api/client";
import { initialSession, sessionReducer, type SessionState } from "./session";

const me = { shopName: "Север" } as Me;

describe("sessionReducer", () => {
  it("ответ /v1/me: 200 → кабинет, 401 → вход, прочее → ошибка", () => {
    expect(sessionReducer(initialSession, { type: "checked", result: { ok: true, data: me } })).toEqual({ kind: "signed-in", me });
    expect(sessionReducer(initialSession, { type: "checked", result: { ok: false, status: 401 } })).toEqual({ kind: "anonymous" });
    expect(sessionReducer(initialSession, { type: "checked", result: { ok: false, status: 503 } })).toEqual({ kind: "error" });
    expect(sessionReducer(initialSession, { type: "check-failed" })).toEqual({ kind: "error" });
  });

  it("вход и выход", () => {
    const anon: SessionState = { kind: "anonymous" };
    const signedIn = sessionReducer(anon, { type: "signed-in", me });
    expect(signedIn).toEqual({ kind: "signed-in", me });
    expect(sessionReducer(signedIn, { type: "signed-out" })).toEqual({ kind: "anonymous" });
  });

  it("поздний ответ проверки не перебивает вход", () => {
    const signedIn: SessionState = { kind: "signed-in", me };
    expect(sessionReducer(signedIn, { type: "checked", result: { ok: false, status: 401 } })).toBe(signedIn);
    expect(sessionReducer(signedIn, { type: "check-failed" })).toBe(signedIn);
  });
});
