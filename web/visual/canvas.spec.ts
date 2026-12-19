import { expect, test, type Browser, type Page, type TestInfo } from "@playwright/test";
import pixelmatch from "pixelmatch";
import { PNG } from "pngjs";
import { ADMIN, golden, names, picture, STOREFRONT } from "./stand.ts";

// Превью конструктора = витрина: один и тот же эталон рисуют настоящий кабинет и настоящая витрина,
// блоки сравниваются попарно — место на странице, размер и картинка. Снимков в репозитории нет:
// эталон вида — сама витрина, поэтому шрифты и система, где идут тесты, не важны.

const widths = { phone: 390, desktop: 1184 };
type Device = keyof typeof widths;

const TOLERANCE = 20; // точек на блок — только на сглаживание

type Rect = { x: number; y: number; width: number; height: number };
type Shot = { rect: Rect; png: PNG };

async function open(browser: Browser, width: number, url: string, headers = {}) {
  const context = await browser.newContext({ viewport: { width, height: 5000 }, extraHTTPHeaders: headers }); // страница целиком без прокрутки: закреплённая шапка на месте
  await context.route("https://cdn/**", (r) => r.fulfill({ body: picture(r.request().url()), contentType: "image/png" }));
  const page = await context.newPage();
  await page.goto(url);
  return page;
}

async function storefront(browser: Browser, name: string, device: Device) {
  const { page } = golden(name);
  return open(browser, widths[device], `${STOREFRONT}/s/${name}-${process.env.RUN}${page.kind === "product" ? page.path : ""}`);
}

async function builder(browser: Browser, name: string, device: Device, width = 1900) {
  const path = golden(name).page.kind === "product" ? "/builder/product" : "/builder";
  const page = await open(browser, width, ADMIN + path, { "x-golden": name });
  await page.waitForResponse((r) => r.url().endsWith("/preview"));
  if (device === "phone") await page.getByRole("radio", { name: "Телефон" }).click();
  await expect(page.locator(`[data-device=${device === "phone" ? "mobile" : device}]`)).toBeVisible();
  return page;
}

/** Холст — в угол окна, чтобы точки легли на ту же сетку; служебное поверх блоков — скрыть. */
const bare = `
  [data-device] { position: fixed !important; inset: 0 auto auto 0; z-index: 99; border-radius: 0 !important; box-shadow: none !important; }
  [data-chrome] { display: none !important; }
  [data-device] [draggable] { outline: none !important; }`;

async function shoot(page: Page, ids: string[]): Promise<Record<string, Shot>> {
  await page.mouse.move(0, 4999);
  await page.waitForLoadState("networkidle");
  // Ленивые фото за краем ленты не грузятся (complete = false) — их и не видно.
  await page.evaluate(() => Promise.all([document.fonts.ready, ...Array.from(document.images).filter((i) => i.complete).map((i) => i.decode())]));
  const shots: Record<string, Shot> = {};
  for (const id of ids) {
    const block = page.locator(`[id="${id}"]`);
    const rect = (await block.boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
    if (rect.height > 0) shots[id] = { rect, png: PNG.sync.read(await block.screenshot({ animations: "disabled" })) };
  }
  return shots;
}

/** Сколько точек отличается; на отличие — три снимка в отчёт: витрина, превью, разница. */
async function compare(id: string, shop: PNG, canvas: PNG, info: TestInfo) {
  const { width, height } = shop;
  const diff = new PNG({ width, height });
  const points = pixelmatch(shop.data, canvas.data, diff.data, width, height, { threshold: 0.01 });
  if (points > TOLERANCE)
    for (const [kind, png] of Object.entries({ shop, canvas, diff })) await info.attach(`${id}-${kind}`, { body: PNG.sync.write(png), contentType: "image/png" });
  return points;
}

for (const name of names.filter((n) => n !== "unknown")) // незнакомых блоков в черновике не бывает
  for (const device of Object.keys(widths) as Device[])
    test(`${name}, ${device}: превью как витрина`, async ({ browser }, info) => {
      const ids = golden(name).blocks.map((b) => b.id);
      const [shopPage, canvasPage] = await Promise.all([storefront(browser, name, device), builder(browser, name, device)]);
      await canvasPage.addStyleTag({ content: bare });
      const [shop, canvas] = await Promise.all([shoot(shopPage, ids), shoot(canvasPage, ids)]);

      expect(Object.keys(shop).length).toBeGreaterThan(2);
      expect(Object.keys(canvas), "те же блоки видны").toEqual(Object.keys(shop));
      for (const [id, { rect, png }] of Object.entries(shop)) {
        expect.soft(canvas[id].rect, `${id}: место и размер`).toEqual(rect);
        if (canvas[id].png.width !== png.width || canvas[id].png.height !== png.height) continue; // уже сказано выше
        expect.soft(await compare(id, png, canvas[id].png, info), `${id}: отличается точек`).toBeLessThanOrEqual(TOLERANCE);
      }
    });

test("узкое окно: страница «компьютер» уменьшена целиком, раскладка прежняя", async ({ browser }) => {
  const page = await builder(browser, "catalog-variants", "desktop", 1300);
  const box = async (selector: string) => (await page.locator(selector).first().boundingBox())!;
  const canvas = await box("[data-device]");
  expect(canvas.width).toBeLessThan(800);
  const top = (await page.locator("#new li").evaluateAll((cards) => cards.map((c) => Math.round(c.getBoundingClientRect().top))));
  expect(new Set(top).size, "пять колонок — все карточки в одном ряду").toBe(1);
  expect((await box("#new li")).width / canvas.width).toBeCloseTo((1152 - 4 * 16) / 5 / 1184, 2);
});

test("блоки на уменьшенном холсте перетаскиваются мышью", async ({ browser }) => {
  const page = await builder(browser, "catalog-variants", "desktop", 1440);
  const order = () => page.locator("[data-device] [draggable]").evaluateAll((blocks) => blocks.map((b) => b.id));
  const [header, ...rest] = await order();
  const slot = page.getByRole("button", { name: "Вставить блок на место 2", exact: true }).locator("..");
  await page.locator("#sizes").dragTo(slot);
  await expect.poll(order).toEqual([header, "sizes", ...rest.filter((id) => id !== "sizes")]);
});
