import createClient from "openapi-fetch";
import { apiBase } from "./config";
import type { components, paths } from "./schema";

export type Me = components["schemas"]["Me"];
export type ProductList = components["schemas"]["ProductList"];
export type ProductListItem = components["schemas"]["ProductListItem"];
export type Product = components["schemas"]["Product"];
export type ProductPhoto = components["schemas"]["ProductPhoto"];
export type Site = components["schemas"]["Site"];
export type SiteTheme = components["schemas"]["SiteTheme"];
export type Page = components["schemas"]["Page"];
export type Block = components["schemas"]["Block"];
export type BlockType = Block["type"];
export type FieldError = components["schemas"]["FieldError"];
export type SyncRun = components["schemas"]["SyncRun"];
export type Problem = components["schemas"]["Problem"];
export type Job = components["schemas"]["Job"];
export type SiteVersion = components["schemas"]["SiteVersion"];
export type SiteVersionDetail = components["schemas"]["SiteVersionDetail"];
export type SiteSummary = components["schemas"]["SiteSummary"];
export type Review = components["schemas"]["Review"];
export type ReviewList = components["schemas"]["ReviewList"];
export type PageDocument = components["schemas"]["PageDocument"];

// Сессия — HttpOnly-cookie на домене API, поэтому каждый запрос с credentials.
export const api = createClient<paths>({ baseUrl: apiBase(), credentials: "include" });
