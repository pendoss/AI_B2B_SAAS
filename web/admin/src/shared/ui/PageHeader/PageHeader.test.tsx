// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { PageHeader } from "./PageHeader";

afterEach(cleanup);

describe("PageHeader", () => {
  it("заголовок h1, ссылка назад, содержимое и действия: второстепенные левее главного", () => {
    render(
      <PageHeader title="Версии витрины" id="t" back={<a href="/">← Все товары</a>} secondary={<button>Отмена</button>} primary={<button>Опубликовать</button>}>
        <p>Витрина работает</p>
      </PageHeader>,
    );
    expect(screen.getByRole("heading", { level: 1, name: "Версии витрины" }).id).toBe("t");
    expect(screen.getByRole("link", { name: "← Все товары" })).toBeTruthy();
    expect(screen.getByText("Витрина работает")).toBeTruthy();
    expect(screen.getAllByRole("button").map((b) => b.textContent)).toEqual(["Отмена", "Опубликовать"]);
  });

  it("hideTitle — заголовок только для читалки экрана", () => {
    render(<PageHeader title="Конструктор" hideTitle />);
    expect(screen.getByRole("heading", { name: "Конструктор" }).className).toBe("srOnly");
  });

  it("без действий — без пустого блока действий", () => {
    const { container } = render(<PageHeader title="Товары" secondary={false} />);
    expect(container.querySelector(".actions")).toBeNull();
    expect(container.querySelector(".back")).toBeNull();
    expect(screen.getByRole("heading", { name: "Товары" }).className).toBe("");
  });
});
