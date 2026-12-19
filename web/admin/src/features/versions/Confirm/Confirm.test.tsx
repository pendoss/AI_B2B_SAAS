// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Confirm } from "./Confirm";

afterEach(cleanup);

describe("Confirm", () => {
  it("вопрос на месте: «Да» — действие, «Отмена» и Escape — без него, фокус возвращается на кнопку", () => {
    const onConfirm = vi.fn();
    render(<Confirm label="Удалить" question="Точно удалить?" onConfirm={onConfirm} />);

    fireEvent.click(screen.getByRole("button", { name: "Удалить" }));
    const group = screen.getByRole("group", { name: "Точно удалить?" });
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Отмена" })); // безопасный выбор
    fireEvent.click(screen.getByRole("button", { name: "Отмена" }));
    expect(group.isConnected).toBe(false);
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Удалить" }));

    fireEvent.click(screen.getByRole("button", { name: "Удалить" }));
    fireEvent.keyDown(screen.getByRole("button", { name: "Отмена" }), { key: "Escape" });
    expect(screen.queryByRole("group")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Удалить" }));
    fireEvent.keyDown(screen.getByRole("button", { name: "Да" }), { key: "Enter" });
    expect(screen.getByRole("group")).toBeTruthy(); // другие клавиши не закрывают
    expect(onConfirm).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Да" }));
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("group")).toBeNull();
  });

  it("недоступна — кнопка выключена", () => {
    render(<Confirm label="Удалить" question="?" disabled onConfirm={() => undefined} />);
    expect((screen.getByRole("button", { name: "Удалить" }) as HTMLButtonElement).disabled).toBe(true);
  });
});
