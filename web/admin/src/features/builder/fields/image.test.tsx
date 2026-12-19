// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { adminApi } from "../../../shared/api/admin";
import { PropField } from "./fields";
import type { Field } from "../model/registry";

// Запрос загрузки подменён целиком: поле проверяется без сети и без разбора multipart
// (сборка формы — в shared/api/admin.test.ts).

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const field: Field = { kind: "image", key: "logo", label: "Логотип", media: "logo", hint: "PNG, JPEG или WebP до 2 МБ" };
const sha = "a".repeat(64);
let last: unknown = "unset";

function Harness({ initial }: { initial?: string }) {
  const [value, setValue] = useState<unknown>(initial);
  return (
    <PropField
      field={field}
      value={value}
      products={[]}
      page="catalog"
      targets={[]}
      onChange={(v) => {
        last = v;
        setValue(v);
      }}
    />
  );
}

const input = () => screen.getByLabelText("Логотип") as HTMLInputElement;
const choose = (f: File) => fireEvent.change(input(), { target: { files: [f] } });
const png = (size = 10) => new File([new Uint8Array(size)], "logo.png", { type: "image/png" });

describe("своя картинка в панели свойств", () => {
  it("загрузка: назначение и файл уходят в API, имя файла — в значение поля, превью", async () => {
    const upload = vi.spyOn(adminApi, "uploadMedia").mockResolvedValue({ ok: true, data: { file: `${sha}.png` } });
    render(<Harness />);
    expect(screen.getByText("Загрузить")).toBeTruthy();
    const f = png();
    choose(f);
    await waitFor(() => expect(last).toBe(`${sha}.png`));
    expect(upload).toHaveBeenCalledWith("logo", f);
    expect(screen.getByRole("img", { name: "Логотип: загружено" }).getAttribute("src")).toContain(`/v1/media/${sha}.png`);
    expect(screen.getByText("Заменить")).toBeTruthy();
  });

  it("проверка до загрузки: SVG и больше 2 МБ — без запроса", () => {
    const upload = vi.spyOn(adminApi, "uploadMedia");
    render(<Harness />);
    choose(new File(["<svg/>"], "x.svg", { type: "image/svg+xml" }));
    expect(screen.getByText("Нужна картинка PNG, JPEG или WebP")).toBeTruthy();
    choose(png((2 << 20) + 1));
    expect(screen.getByText("Файл больше 2 МБ")).toBeTruthy();
    expect(upload).not.toHaveBeenCalled();
    expect(input().getAttribute("aria-describedby")).toContain("-err");
  });

  it("ошибка сервера, 401 и сбой сети — текст; «Убрать» очищает поле", async () => {
    const upload = vi.spyOn(adminApi, "uploadMedia");
    render(<Harness initial={`${sha}.webp`} />);
    upload.mockResolvedValueOnce({ ok: false, status: 415, problem: { title: "Нужна картинка PNG, JPEG или WebP", detail: "SVG и другие форматы не принимаются." } });
    choose(png());
    expect(await screen.findByText("SVG и другие форматы не принимаются.")).toBeTruthy();
    upload.mockResolvedValueOnce({ ok: false, status: 401 });
    choose(png());
    expect(await screen.findByText("Сессия закончилась — войдите снова")).toBeTruthy();
    upload.mockRejectedValueOnce(new TypeError("network down"));
    choose(png());
    expect(await screen.findByText("Не удалось загрузить картинку. Попробуйте ещё раз.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Убрать" }));
    expect(last).toBeUndefined();
    expect(screen.queryByRole("img")).toBeNull();
  });
});
