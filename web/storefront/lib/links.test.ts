import { describe, expect, it } from "vitest";
import { productNmId, SLUG, wbUrl } from "./links";

describe("адреса витрины", () => {
  it("nmId из адреса товара: значим только nmId", () => {
    expect([productNmId("101-kurtka"), productNmId("101"), productNmId("kurtka"), productNmId("101-Куртка"), productNmId("1".repeat(16))]).toEqual([101, 101, null, null, null]);
  });

  it("карточка WB с UTM; адрес магазина", () => {
    expect(wbUrl(101, "sever")).toBe("https://www.wildberries.ru/catalog/101/detail.aspx?utm_source=wbsite&utm_medium=storefront&utm_campaign=sever");
    expect([SLUG.test("sever"), SLUG.test("Sever"), SLUG.test("ab"), SLUG.test("-ab-")]).toEqual([true, false, false, false]);
  });
});
