// @vitest-environment jsdom
import { choose, isOn, optionsOf } from "../../../test/kit";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it } from "vitest";
import type { ProductListItem } from "../../../shared/api/client";
import { PropField } from "./fields";
import { registry, type Field, type PageKind } from "../model/registry";

// Защитные тесты полей панели свойств: редактор ссылок, кнопка баннера, карточки,
// контакты подвала и выбор товаров.

afterEach(cleanup);

const products = [1, 2, 3].map(
  (nm) => ({ id: `p${nm}`, nmId: nm, title: `Товар ${nm}`, vendorCode: `V-${nm}`, photosCount: 1, visible: false, status: "active" }) as ProductListItem,
);

let last: unknown;

const targets: [string, string][] = [
  ["grid", "К блоку: Сетка товаров"],
  ["about", "К блоку: Текст"],
];

function Harness({ field, initial, page = "catalog" }: { field: Field; initial: unknown; page?: PageKind }) {
  const [value, setValue] = useState(initial);
  return (
    <PropField
      field={field}
      value={value}
      products={products}
      page={page}
      targets={targets}
      onChange={(v) => {
        last = v;
        setValue(v);
      }}
    />
  );
}

const linksField: Field = { kind: "links", key: "links", label: "Ссылки" };
const sourceField: Field = { kind: "source", key: "source", label: "Какие товары" };
const link = (label: string, url = `https://${label}.ru`) => ({ label, action: { type: "open_url", url, newTab: true } });
const input = (name: string) => screen.getByLabelText(name) as HTMLInputElement;

describe("LinksField", () => {
  it("добавить ссылку — пустая строка с https://", () => {
    last = undefined;
    render(<Harness field={linksField} initial={[]} />);
    fireEvent.click(screen.getByText("Добавить ссылку"));
    expect(last).toEqual([link("", "https://")]);
    expect(input("Подпись ссылки 1").value).toBe("");
    expect(input("Адрес ссылки 1").value).toBe("https://");
  });

  it("правка подписи и адреса меняет только свою строку, фокус остается в поле", () => {
    render(<Harness field={linksField} initial={[link("a"), link("b"), link("c")]} />);
    const label = input("Подпись ссылки 2");
    label.focus();
    fireEvent.change(label, { target: { value: "Доставка" } });
    expect(document.activeElement).toBe(label);
    expect(input("Подпись ссылки 2").value).toBe("Доставка");
    fireEvent.change(input("Адрес ссылки 3"), { target: { value: "https://x.ru" } });
    expect(last).toEqual([link("a"), link("Доставка", "https://b.ru"), link("c", "https://x.ru")]);
  });

  it("удалить ссылку из середины — остальные строки со своими значениями", () => {
    render(<Harness field={linksField} initial={[link("a"), link("b"), link("c")]} />);
    fireEvent.click(screen.getByLabelText("Убрать ссылку 2"));
    expect(last).toEqual([link("a"), link("c")]);
    expect([input("Подпись ссылки 1").value, input("Подпись ссылки 2").value]).toEqual(["a", "c"]);
    expect(input("Адрес ссылки 2").value).toBe("https://c.ru");
    expect(screen.queryByLabelText("Подпись ссылки 3")).toBeNull();
    const label = input("Подпись ссылки 2");
    label.focus();
    fireEvent.change(label, { target: { value: "cc" } });
    expect(document.activeElement).toBe(label);
    expect(last).toEqual([link("a"), link("cc", "https://c.ru")]);
  });

  it("адрес не https — поле отмечено ошибкой; восемь ссылок — кнопки «Добавить» нет", () => {
    render(<Harness field={linksField} initial={[link("a", "http://a.ru"), ...Array.from({ length: 7 }, (_, i) => link(`l${i}`))]} />);
    expect(input("Адрес ссылки 1").getAttribute("aria-invalid")).toBe("true");
    expect(input("Адрес ссылки 2").getAttribute("aria-invalid")).toBe("false");
    expect(screen.queryByText("Добавить ссылку")).toBeNull();
  });
});

describe("LinksField: куда ведёт ссылка", () => {
  const target = (name: string) => screen.getByLabelText(name);

  it("сайт ↔ блок страницы: у блока нет поля адреса, обратно — снова https://", () => {
    render(<Harness field={linksField} initial={[link("a")]} />);
    expect(optionsOf("Цель ссылки 1")).toEqual(["Ссылка на сайт", "К блоку: Сетка товаров", "К блоку: Текст"]);
    choose("Цель ссылки 1", "К блоку: Сетка товаров");
    expect(last).toEqual([{ label: "a", action: { type: "scroll_to", blockId: "grid" } }]);
    expect(screen.queryByLabelText("Адрес ссылки 1")).toBeNull();
    fireEvent.change(input("Подпись ссылки 1"), { target: { value: "Товары" } });
    expect(last).toEqual([{ label: "Товары", action: { type: "scroll_to", blockId: "grid" } }]);
    choose("Цель ссылки 1", "Ссылка на сайт");
    expect(last).toEqual([link("Товары", "https://")]);
    expect(input("Адрес ссылки 1").value).toBe("https://");
  });

  it("блок, к которому вела ссылка, удалили — выбор отмечен ошибкой", () => {
    render(<Harness field={linksField} initial={[{ label: "a", action: { type: "scroll_to", blockId: "gone" } }]} />);
    expect(target("Цель ссылки 1").getAttribute("aria-invalid")).toBe("true");
    expect(target("Цель ссылки 1").textContent).toBe("Блок удалён — выберите другой");
  });

  it("кнопка баннера: добавить — одна строка без номера, убрать — поле пропадает (undefined)", () => {
    const cta: Field = { kind: "link", key: "cta", label: "Кнопка" };
    render(<Harness field={cta} initial={undefined} />);
    fireEvent.click(screen.getByText("Добавить кнопку"));
    expect(last).toEqual(link("", "https://"));
    expect(screen.queryByText("Добавить кнопку")).toBeNull(); // не больше одной
    fireEvent.change(input("Подпись кнопки"), { target: { value: "Смотреть" } });
    choose("Цель кнопки", "К блоку: Сетка товаров");
    expect(last).toEqual({ label: "Смотреть", action: { type: "scroll_to", blockId: "grid" } });
    fireEvent.click(screen.getByLabelText("Убрать кнопку"));
    expect(last).toBeUndefined();
    expect(screen.queryByLabelText("Подпись кнопки")).toBeNull();
  });

  it("ошибка сервера связана с группой полей", () => {
    render(<PropField field={linksField} value={[]} onChange={() => undefined} products={[]} page="catalog" targets={[]} error="Ссылка 1: подпись от 1 до 40 символов" />);
    const group = screen.getByRole("group", { name: "Ссылки" });
    expect(document.getElementById(group.getAttribute("aria-describedby")!)?.textContent).toBe("Ссылка 1: подпись от 1 до 40 символов");
  });
});

describe("CardsField", () => {
  const cards: Field = { kind: "cards", key: "items", label: "Карточки" };

  it("правка, добавление до 4 и удаление; последнюю карточку убрать нельзя", () => {
    render(<Harness field={cards} initial={registry.features.defaults("catalog").items} />);
    fireEvent.change(input("Текст карточки 2"), { target: { value: "30 дней" } });
    expect(last).toEqual([
      { title: "Доставка WB", text: "Привезём за 1–3 дня" },
      { title: "Возврат", text: "30 дней" },
    ]);
    fireEvent.click(screen.getByText("Добавить карточку"));
    fireEvent.click(screen.getByText("Добавить карточку"));
    expect((last as unknown[]).length).toBe(4);
    expect((last as unknown[])[3]).toEqual({ title: "", text: "" });
    expect(screen.queryByText("Добавить карточку")).toBeNull();
    for (const n of [4, 3, 2]) fireEvent.click(screen.getByLabelText(`Убрать карточку ${n}`));
    expect(last).toEqual([{ title: "Доставка WB", text: "Привезём за 1–3 дня" }]);
    expect((screen.getByLabelText("Убрать карточку 1") as HTMLButtonElement).disabled).toBe(true);
    fireEvent.change(input("Заголовок карточки 1"), { target: { value: "Гарантия" } });
    expect(last).toEqual([{ title: "Гарантия", text: "Привезём за 1–3 дня" }]);
  });
});

describe("контакты подвала", () => {
  const field = (key: string) => registry.footer.fields.find((f) => f.key === key)!;

  it("неверный телефон и Telegram отмечены с пояснением; пусто и верно — без ошибки", () => {
    for (const [key, label, bad, good] of [
      ["phone", "Телефон", "8-800", "+7 (900) 123-45-67"],
      ["whatsapp", "WhatsApp", "+7 abc", "+79001234567"],
      ["telegram", "Telegram", "@ab", "@sever_shop"],
    ]) {
      render(<Harness field={field(key)} initial="" />);
      const el = input(label);
      expect(el.getAttribute("aria-invalid")).toBe("false");
      fireEvent.change(el, { target: { value: bad } });
      expect(el.getAttribute("aria-invalid")).toBe("true");
      expect(document.getElementById(el.getAttribute("aria-describedby")!)?.textContent).toContain(label);
      fireEvent.change(el, { target: { value: good } });
      expect(el.getAttribute("aria-invalid")).toBe("false");
      expect(last).toBe(good);
      cleanup();
    }
  });
});

describe("SelectField", () => {
  it("не задано — показан первый вариант; необязательное поле можно сбросить, число остаётся числом", () => {
    render(<Harness field={registry.text.fields.find((f) => f.key === "align")!} initial={undefined} />);
    expect(screen.getByLabelText("Выравнивание").textContent).toBe("По левому краю");
    cleanup();
    render(<Harness field={registry.reviews.fields.find((f) => f.key === "minRating")!} initial={undefined} />);
    choose("Оценка не ниже", "4 ★");
    expect(last).toBe(4);
    choose("Оценка не ниже", "Любая");
    expect(last).toBeUndefined();
  });
});

describe("SourceField", () => {
  it("«Похожие» — только на странице товара", () => {
    render(<Harness field={sourceField} initial={{ kind: "all_visible" }} />);
    expect(screen.queryByLabelText("Похожие (тот же предмет на WB)")).toBeNull();
    cleanup();
    render(<Harness field={sourceField} initial={{ kind: "all_visible" }} page="product" />);
    fireEvent.click(screen.getByLabelText("Похожие (тот же предмет на WB)"));
    expect(last).toEqual({ kind: "same_subject" });
    expect(isOn(screen.getByLabelText("Похожие (тот же предмет на WB)"))).toBe(true);
  });

  const box = (title: string) => screen.getByRole("checkbox", { name: new RegExp(title) });

  it("ручной выбор: порядок как выбирали, снятие отметки", () => {
    render(<Harness field={sourceField} initial={{ kind: "all_visible" }} />);
    fireEvent.click(screen.getByLabelText("Выбрать вручную"));
    expect(last).toEqual({ kind: "manual", nmIds: [] });
    fireEvent.click(box("Товар 3"));
    fireEvent.click(box("Товар 1"));
    expect(last).toEqual({ kind: "manual", nmIds: [3, 1] });
    expect(screen.getByText("Выбрано: 2. Порядок — как выбирали.")).toBeTruthy();
    expect([isOn(box("Товар 1")), isOn(box("Товар 2")), isOn(box("Товар 3"))]).toEqual([true, false, true]);
    fireEvent.click(box("Товар 3"));
    expect(last).toEqual({ kind: "manual", nmIds: [1] });
    fireEvent.click(screen.getByLabelText("Все товары, показанные на витрине"));
    expect(last).toEqual({ kind: "all_visible" });
  });

  it("поиск по названию, артикулу и nmID", () => {
    render(<Harness field={sourceField} initial={{ kind: "manual", nmIds: [2] }} />);
    const search = screen.getByLabelText("Поиск товара");
    const shown = () => Array.from(document.querySelectorAll(".picker li")).map((li) => li.textContent?.split(" ·")[0]);
    expect(shown()).toEqual(["Товар 1", "Товар 2", "Товар 3"]);
    fireEvent.change(search, { target: { value: "v-3" } });
    expect(shown()).toEqual(["Товар 3"]);
    fireEvent.change(search, { target: { value: "2" } });
    expect(shown()).toEqual(["Товар 2"]);
    fireEvent.change(search, { target: { value: "товар 1" } });
    expect(shown()).toEqual(["Товар 1"]);
  });
});
