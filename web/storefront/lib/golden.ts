import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Doc } from "./types";

// Эталоны testdata/pages — общие с тестами Go (internal/blocks): Go собирает ровно эти
// документы, витрина рисует их без ошибок. Только для тестов.
export const golden = (name: string): Doc => JSON.parse(readFileSync(join(__dirname, "../../../testdata/pages", `${name}.json`), "utf8"));
