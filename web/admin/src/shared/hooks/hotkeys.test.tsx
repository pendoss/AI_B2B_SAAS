// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { HotkeysHelp } from "../../app/HotkeysHelp/HotkeysHelp";
import { keyCode, matches, MOD, useHotkeys, type Hotkey } from "./hotkeys";

afterEach(cleanup);

const key = (code: string, mods: Partial<Record<"ctrlKey" | "metaKey" | "altKey" | "shiftKey", boolean>> = {}) => ({
  code,
  key: "",
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  shiftKey: false,
  ...mods,
});
const h = (extra: Partial<Hotkey>): Hotkey => ({ code: "KeyS", keys: "", label: "", group: "", run: () => undefined, ...extra });

describe("горячие клавиши", () => {
  it("matches: клавиша по e.code, модификаторы точно; при вводе — только inField", () => {
    expect(MOD).toBe("Ctrl+"); // jsdom — не Mac
    expect(matches(key("KeyS", { ctrlKey: true }), h({ mod: true }), false)).toBe(true);
    expect(matches(key("KeyS"), h({ mod: true }), false)).toBe(false);
    expect(matches(key("KeyS", { ctrlKey: true, shiftKey: true }), h({ mod: true }), false)).toBe(false);
    expect(matches(key("KeyS", { ctrlKey: true }), h({ mod: true }), true)).toBe(false);
    expect(matches(key("KeyS", { ctrlKey: true }), h({ mod: true, inField: true }), true)).toBe(true);
    expect(matches(key("ArrowUp", { altKey: true }), h({ code: "ArrowUp", alt: true }), false)).toBe(true);
    const help = h({ code: "Slash", shift: true, char: "?" });
    expect(matches({ ...key("Digit7", { shiftKey: true }), key: "?" }, help, false)).toBe(true); // «?» в русской раскладке
    expect(matches(key("Slash", { shiftKey: true }), help, false)).toBe(true); // та же физическая клавиша, что в английской
    expect(matches({ ...key("Slash"), key: "." }, help, false)).toBe(false);
  });

  it("keyCode: e.code, а без него — по e.key; кириллица без code не совпадает ни с чем", () => {
    expect(keyCode({ code: "KeyS", key: "ы" })).toBe("KeyS"); // русская раскладка — та же клавиша
    expect([keyCode({ code: "", key: "?" }), keyCode({ code: "", key: "s" }), keyCode({ code: "", key: "Escape" }), keyCode({ code: "", key: "ы" })]).toEqual([
      "Slash",
      "KeyS",
      "Escape",
      "ы",
    ]);
  });

  function Screen({ active, run }: { active: boolean; run: () => void }) {
    useHotkeys(
      [
        { code: "KeyZ", mod: true, keys: "Ctrl+Z", label: "Отменить", group: "Конструктор", run },
        { code: "Backspace", keys: "", label: "", group: "Конструктор", hidden: true, run },
        { code: "Slash", keys: "/", label: "Поиск", group: "Товары", run },
      ],
      active,
    );
    return <input aria-label="Поле" />;
  }

  it("useHotkeys: срабатывает на окне, не при вводе текста и не на скрытом экране; «?» показывает активные", () => {
    const run = vi.fn();
    const { rerender } = render(<Screen active run={run} />);
    fireEvent.keyDown(window, { code: "KeyZ", ctrlKey: true });
    fireEvent.keyDown(screen.getByLabelText("Поле"), { code: "Slash" });
    expect(run).toHaveBeenCalledTimes(1);

    const close = vi.fn();
    render(<HotkeysHelp onClose={close} />);
    expect(screen.getByRole("heading", { name: "Конструктор" })).toBeTruthy();
    expect(screen.getAllByRole("term").map((t) => t.textContent)).toEqual(["Отменить", "Поиск"]); // скрытое сочетание не показано
    fireEvent.change(screen.getByLabelText("Найти действие"), { target: { value: "поиск" } });
    expect(screen.queryByRole("heading", { name: "Конструктор" })).toBeNull();
    fireEvent.change(screen.getByLabelText("Найти действие"), { target: { value: "нет такого" } });
    expect(screen.getByText("Ничего не найдено.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Закрыть" }));
    expect(close).toHaveBeenCalled();

    rerender(<Screen active={false} run={run} />);
    fireEvent.keyDown(window, { code: "KeyZ", ctrlKey: true });
    expect(run).toHaveBeenCalledTimes(1);
  });
});
