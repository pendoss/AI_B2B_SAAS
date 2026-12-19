// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Photo } from "./Photo";

afterEach(cleanup);

describe("Photo", () => {
  it("нет ссылки — «Нет фото»", () => {
    render(<Photo alt="Куртка" />);
    expect(screen.getByRole("img", { name: "Нет фото" }).textContent).toBe("Нет фото");
  });

  it("ссылка не открылась — «Не удалось загрузить фото» вместо битой картинки", () => {
    render(<Photo src="https://cdn/broken.webp" alt="Куртка" />);
    fireEvent.error(screen.getByRole("img", { name: "Куртка" }));
    const stub = screen.getByRole("img", { name: "Не удалось загрузить фото" });
    expect(stub.textContent).toBe("Не удалось загрузить фото");
    expect(stub.className).toContain("failed");
    expect(screen.queryByRole("img", { name: "Куртка" })).toBeNull();
  });

  it("новая ссылка после ошибки — снова пробует загрузить", () => {
    const { rerender } = render(<Photo src="https://cdn/1.webp" alt="Куртка" />);
    fireEvent.error(screen.getByRole("img", { name: "Куртка" }));
    rerender(<Photo src="https://cdn/2.webp" alt="Куртка" />);
    expect((screen.getByRole("img", { name: "Куртка" }) as HTMLImageElement).src).toBe("https://cdn/2.webp");
  });

  it("миниатюра — короткий значок, полный текст в подписи", () => {
    render(<Photo src="https://cdn/1.webp" alt="" compact />);
    fireEvent.error(document.querySelector("img")!);
    const stub = screen.getByRole("img", { name: "Не удалось загрузить фото" });
    expect(stub.textContent).toBe("!");
    expect(stub.getAttribute("title")).toBe("Не удалось загрузить фото");
  });
});
