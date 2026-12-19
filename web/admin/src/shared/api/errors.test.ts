import { describe, expect, it } from "vitest";
import { loginErrorMessage, reviewsStatusText, syncStatusText } from "./errors";

describe("loginErrorMessage", () => {
  it("показывает причину 422 от сервера", () => {
    expect(loginErrorMessage(422, { detail: "Включите категорию «Вопросы и отзывы»" })).toBe("Включите категорию «Вопросы и отзывы»");
  });
  it.each([
    [400, /не похоже на токен WB/],
    [429, /Слишком много попыток/],
    [502, /Wildberries не ответил/],
    [503, /Wildberries не ответил/],
    [504, /Wildberries не ответил/],
    [501, /пока недоступен/],
  ])("код %i", (status, text) => {
    expect(loginErrorMessage(status)).toMatch(text);
  });
  it("422 без причины от сервера: заголовок, иначе текст по умолчанию", () => {
    expect(loginErrorMessage(422, { title: "Токен не подходит" })).toBe("Токен не подходит");
    expect(loginErrorMessage(422)).toMatch(/«Контент» и «Вопросы и отзывы»/);
  });
  it("для неизвестного кода — общий текст без деталей", () => {
    expect(loginErrorMessage(500)).toMatch(/Не удалось войти/);
  });
});

describe("syncStatusText", () => {
  it("нет импорта", () => expect(syncStatusText()).toMatch(/не запускался/));
  it("идёт", () => expect(syncStatusText({ status: "running", added: 0, updated: 0, failed: 0 })).toMatch(/Загружаем/));
  it("прерван", () =>
    expect(syncStatusText({ status: "failed", added: 2, updated: 0, failed: 0 })).toMatch(/Импорт прервался.*сохранены/));
  it("готов без ошибок", () =>
    expect(syncStatusText({ status: "done", added: 3, updated: 1, failed: 0 })).toBe("Импорт завершён: добавлено 3, обновлено 1"));
  it("готов с ошибками", () =>
    expect(syncStatusText({ status: "done", added: 3, updated: 1, failed: 2 })).toBe("Импорт завершён: добавлено 3, обновлено 1, с ошибками 2"));
});

describe("reviewsStatusText", () => {
  const run = (status: string, nextAt?: string) => ({ status, added: 30, updated: 2, nextAt });
  it.each([
    [undefined, "Отзывы ещё не загружались"],
    [run("running"), "Загружаем отзывы с Wildberries…"],
    [run("running", "2026-12-19T14:20:00"), "Отзывы загружаются частями, добавлено 30. Wildberries разрешит продолжить в 14:20."],
    [run("done"), "Отзывы загружены: добавлено 30, обновлено 2"],
    [run("failed"), "Отзывы не обновились. Ранее загруженные сохранены."],
  ])("%j", (r, text) => expect(reviewsStatusText(r)).toBe(text));
});
