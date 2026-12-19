import { fireEvent, screen } from "@testing-library/react";

// Работа с компонентами @larek/ui в тестах — с клавиатуры, как её поддерживает Radix.

const press = (el: Element, key: string) => fireEvent.keyDown(el, { key });

/** Флажок, переключатель или вариант отмечен. */
export const isOn = (el: Element) => el.getAttribute("aria-checked") === "true";

/** Варианты списка с подписью label; список после этого закрыт. */
export function optionsOf(label: string): (string | null)[] {
  press(screen.getByLabelText(label), "Enter");
  const names = screen.getAllByRole("option").map((o) => o.textContent);
  press(screen.getByRole("listbox"), "Escape");
  return names;
}

/** Выбрать вариант в списке с подписью label. */
export function choose(label: string, option: string) {
  press(screen.getByLabelText(label), "Enter");
  press(screen.getByRole("option", { name: option }), "Enter");
}

/** Открыть меню кнопкой trigger. */
export const openMenu = (trigger: Element) => press(trigger, "Enter");
