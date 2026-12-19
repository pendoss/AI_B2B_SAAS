// @vitest-environment jsdom
import { calls, me, mockApi } from "../../../test/fetchMock";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Login } from "./Login";

afterEach(cleanup);

const TOKEN = "eyJhbGciOiJFUzI1NiJ9.payload.signature";

function fill(token = TOKEN, consent = true) {
  fireEvent.change(screen.getByLabelText("Токен WB API"), { target: { value: `  ${token}  ` } });
  if (consent) fireEvent.click(screen.getByRole("checkbox"));
}

// Защитные тесты формы входа.
describe("Login", () => {
  it("кнопка выключена без согласия и с коротким токеном", () => {
    mockApi({});
    render(<Login onSignedIn={() => undefined} />);
    const button = screen.getByRole("button", { name: "Подключить магазин" }) as HTMLButtonElement;
    expect(button.disabled).toBe(true);
    fill("short", true);
    expect(button.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Токен WB API"), { target: { value: TOKEN } });
    expect(button.disabled).toBe(false);
  });

  it("успешный вход: токен без пробелов, onSignedIn с ответом сервера", async () => {
    mockApi({ "POST /v1/session": { status: 200, body: me } });
    const onSignedIn = vi.fn();
    render(<Login onSignedIn={onSignedIn} />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "Подключить магазин" }));
    await vi.waitFor(() => expect(onSignedIn).toHaveBeenCalledWith(me));
    expect(calls[0].body).toEqual({ token: TOKEN });
  });

  it("422 — показывает причину от сервера", async () => {
    mockApi({
      "POST /v1/session": { status: 422, body: { title: "Токену не хватает категорий", status: 422, detail: "Создайте токен с категориями «Вопросы и отзывы»." } },
    });
    render(<Login onSignedIn={() => undefined} />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "Подключить магазин" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Создайте токен с категориями «Вопросы и отзывы».");
  });

  it("502 — текст про недоступный WB", async () => {
    mockApi({ "POST /v1/session": { status: 502, body: { title: "x", status: 502 } } });
    render(<Login onSignedIn={() => undefined} />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "Подключить магазин" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/Wildberries не ответил/);
  });

  it("сеть упала — общий текст", async () => {
    mockApi({ "POST /v1/session": { status: 0 } });
    render(<Login onSignedIn={() => undefined} />);
    fill();
    fireEvent.click(screen.getByRole("button", { name: "Подключить магазин" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/Не удалось войти/);
  });
});

describe("Login: демо", () => {
  it("«Посмотреть демо» — вход без токена и согласия, в кабинет с ответом сервера", async () => {
    const demoMe = { ...me, shopName: "Demo", demo: true };
    mockApi({ "POST /v1/session/demo": { status: 200, body: demoMe } });
    const onSignedIn = vi.fn();
    render(<Login onSignedIn={onSignedIn} />);
    fireEvent.click(screen.getByRole("button", { name: "Посмотреть демо" }));
    expect(screen.getByRole("button", { name: "Открываем демо…" })).toBeTruthy();
    await vi.waitFor(() => expect(onSignedIn).toHaveBeenCalledWith(demoMe));
    expect(calls.map((c) => c.path)).toEqual(["/v1/session/demo"]);
  });

  it("демо недоступно — понятный текст, кнопка снова работает", async () => {
    mockApi({ "POST /v1/session/demo": { status: 503 } });
    render(<Login onSignedIn={() => undefined} />);
    fireEvent.click(screen.getByRole("button", { name: "Посмотреть демо" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Демо сейчас недоступно. Попробуйте через минуту.");
    expect((screen.getByRole("button", { name: "Посмотреть демо" }) as HTMLButtonElement).disabled).toBe(false);
  });
});
