// @vitest-environment jsdom
import { isOn } from "../../../test/kit";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { VisibilitySwitch } from "./VisibilitySwitch";

afterEach(cleanup);

describe("VisibilitySwitch", () => {
  it("роль switch, подпись с названием товара, клик сообщает новое значение", () => {
    const onChange = vi.fn();
    render(<VisibilitySwitch product={{ title: "Кружка", status: "active", visible: false }} onChange={onChange} />);
    const sw = screen.getByRole("switch", { name: "На витрине: Кружка" }) as HTMLInputElement;
    expect(isOn(sw)).toBe(false);
    fireEvent.click(sw);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it("архивный: выключен и недоступен, даже если отмечен", () => {
    render(<VisibilitySwitch product={{ title: "Шапка", status: "archived", visible: true }} onChange={() => undefined} />);
    const sw = screen.getByRole("switch", { name: "Снят с продажи: Шапка" }) as HTMLInputElement;
    expect([isOn(sw), sw.disabled]).toEqual([false, true]);
  });
});
