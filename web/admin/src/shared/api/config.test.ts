import { describe, expect, it } from "vitest";
import { apiBase } from "./config";

describe("apiBase", () => {
  it("prod", () => {
    expect(apiBase({ hostname: "wbsite-admin.larek.tech", origin: "https://wbsite-admin.larek.tech" })).toBe("https://wbsite-api.larek.tech");
  });
  it("staging", () => {
    expect(apiBase({ hostname: "staging.k.larek.tech", origin: "https://staging.k.larek.tech" })).toBe("https://staging.k.larek.tech/api/wbsite-api");
  });
  it("local", () => {
    expect(apiBase({ hostname: "localhost", origin: "http://localhost:5173" })).toBe("http://localhost:5173/api/wbsite-api");
  });
});
