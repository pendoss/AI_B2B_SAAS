// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { CABINET, useCommands, type Command } from "../../shared/hooks/commands";
import { CommandMenu } from "./CommandMenu";

afterEach(cleanup);

function Screen({ commands, active = true }: { commands: Command[]; active?: boolean }) {
  const [open, setOpen] = useState(false);
  useCommands(() => commands, active);
  return (
    <>
      <button onClick={() => setOpen(true)}>Открыть</button>
      {open && <CommandMenu onClose={() => setOpen(false)} />}
    </>
  );
}

const input = () => screen.getByRole("combobox", { name: "Команда" });
const options = () => screen.getAllByRole("option").map((o) => o.textContent);
const selected = () => screen.getByRole("option", { selected: true }).textContent;

describe("CommandMenu", () => {
  it("команды открытого раздела — первыми, общие — после; скрытого раздела нет", () => {
    const run = vi.fn();
    render(
      <>
        <Screen commands={[{ label: "Перейти: Версии", group: CABINET, run }]} />
        <Screen commands={[{ label: "Сохранить страницу", group: "Конструктор", keys: "Ctrl+S", run }]} />
        <Screen active={false} commands={[{ label: "Скрытый раздел", group: "Товары", run }]} />
      </>,
    );
    fireEvent.click(screen.getAllByRole("button", { name: "Открыть" })[0]);
    expect(options()).toEqual(["Сохранить страницуCtrl+S", "Перейти: Версии"]);
  });

  it("↑/↓ по кругу, Enter выполняет выбранную и закрывает меню", () => {
    const save = vi.fn();
    const go = vi.fn();
    render(
      <Screen
        commands={[
          { label: "Сохранить страницу", group: "Конструктор", run: save },
          { label: "Перейти: Версии", group: CABINET, run: go },
        ]}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Открыть" }));
    expect(input().getAttribute("aria-activedescendant")).toBe(screen.getAllByRole("option")[0].id);
    fireEvent.keyDown(input(), { key: "ArrowUp" });
    expect(selected()).toBe("Перейти: Версии");
    fireEvent.keyDown(input(), { key: "ArrowDown" });
    expect(selected()).toBe("Сохранить страницу");
    fireEvent.keyDown(input(), { key: "ArrowDown" });
    fireEvent.keyDown(input(), { key: "Enter" });
    expect(go).toHaveBeenCalledTimes(1);
    expect(save).not.toHaveBeenCalled();
    expect(screen.queryByRole("combobox")).toBeNull();
  });

  it("фильтр сбрасывает выбор на первую; клик выполняет; пусто — Enter ничего не делает; Esc закрывает", () => {
    const run = vi.fn();
    render(
      <Screen
        commands={[
          { label: "Перейти к товару: Куртка", group: "Товары", run },
          { label: "Перейти к товару: Шапка", group: "Товары", run: () => run("шапка") },
        ]}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Открыть" }));
    fireEvent.keyDown(input(), { key: "ArrowDown" });
    fireEvent.change(input(), { target: { value: " ШАП " } });
    expect(options()).toEqual(["Перейти к товару: Шапка"]);
    expect(selected()).toBe("Перейти к товару: Шапка");

    fireEvent.change(input(), { target: { value: "нет такого" } });
    expect(screen.getByText("Ничего не найдено.")).toBeTruthy();
    expect(input().getAttribute("aria-activedescendant")).toBeNull();
    fireEvent.keyDown(input(), { key: "ArrowDown" });
    fireEvent.keyDown(input(), { key: "Enter" });
    fireEvent.keyDown(input(), { key: "a" });
    expect(run).not.toHaveBeenCalled();

    fireEvent.keyDown(input(), { key: "Escape" });
    expect(screen.queryByRole("combobox")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Открыть" }));
    fireEvent.mouseMove(screen.getAllByRole("option")[1]);
    expect(selected()).toBe("Перейти к товару: Шапка");
    fireEvent.click(screen.getAllByRole("option")[1]);
    expect(run).toHaveBeenCalledWith("шапка");
  });
});
