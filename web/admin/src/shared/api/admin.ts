import { pageRequest } from "../../features/builder/model/document";
import { apiBase } from "./config";
import {
  api,
  type Block,
  type Job,
  type Me,
  type Page,
  type PageDocument,
  type Problem,
  type Product,
  type ProductList,
  type Review,
  type ReviewList,
  type Site,
  type SiteSummary,
  type SiteTheme,
  type SiteVersion,
  type SiteVersionDetail,
  type SyncRun,
} from "./client";

// Фасад над API кабинета: экраны вызывают понятные методы и получают результат
// одного вида, не зная про openapi-fetch, пути и разбор ответов.

export type ApiResult<T> = { ok: true; data: T } | { ok: false; status: number; problem?: Partial<Problem> };

export type MediaKind = "logo" | "banner";

export type ProductsQuery = { limit: number; cursor?: string; q?: string };

function toResult<T>(r: { data?: T; error?: unknown; response: Response }): ApiResult<T> {
  if (r.data !== undefined) return { ok: true, data: r.data };
  return { ok: false, status: r.response.status, problem: r.error as Partial<Problem> | undefined };
}

/** Сеть упала — как ответ со статусом 0: вызывающему не нужен try/catch. */
export function settle<T>(p: Promise<ApiResult<T>>): Promise<ApiResult<T>> {
  return p.catch(() => ({ ok: false as const, status: 0 }));
}

export const adminApi = {
  /** Текущее пространство продавца; 401 — не вошёл. */
  async me(): Promise<ApiResult<Me>> {
    return toResult(await api.GET("/v1/me"));
  },

  /** Вход по токену WB; сервер ставит cookie сессии. */
  async login(token: string): Promise<ApiResult<Me>> {
    return toResult(await api.POST("/v1/session", { body: { token: token.trim() } }));
  },

  /** Вход в демо-магазин без токена: заполненный кабинет, только просмотр. */
  async demo(): Promise<ApiResult<Me>> {
    return toResult(await api.POST("/v1/session/demo"));
  },

  /** Выход; ошибки не важны — продавец всё равно попадает на экран входа. */
  async logout(): Promise<void> {
    await api.DELETE("/v1/session").catch(() => undefined);
  },

  async products(query: ProductsQuery): Promise<ApiResult<ProductList>> {
    return toResult(await api.GET("/v1/products", { params: { query } }));
  },

  /** Товар целиком; 404 — нет такого в пространстве продавца. */
  async product(id: string): Promise<ApiResult<Product>> {
    return toResult(await api.GET("/v1/products/{id}", { params: { path: { id } } }));
  },

  /** Показать товар на витрине или скрыть; 404 — чужой, 422 — архивный. */
  async setVisible(id: string, visible: boolean): Promise<ApiResult<Product>> {
    return toResult(await api.PATCH("/v1/products/{id}", { params: { path: { id } }, body: { visible } }));
  },

  /** Включить или выключить отзывы товара на витрине. */
  async setReviewsVisible(id: string, reviewsVisible: boolean): Promise<ApiResult<Product>> {
    return toResult(await api.PATCH("/v1/products/{id}", { params: { path: { id } }, body: { reviewsVisible } }));
  },

  /** Показать или скрыть все товары магазина; changed — у скольких изменилось. */
  async setVisibleAll(visible: boolean): Promise<ApiResult<{ changed: number }>> {
    return toResult(await api.POST("/v1/products/bulk", { body: { all: true, visible } }));
  },

  /** Показать или скрыть выбранные товары. */
  async setVisibleMany(ids: string[], visible: boolean): Promise<ApiResult<{ changed: number }>> {
    return toResult(await api.POST("/v1/products/bulk", { body: { ids, visible } }));
  },

  /** Отзывы товара для модерации: закреплённые первыми, затем новые; 404 — чужой товар. */
  async reviews(productId: string, offset = 0, limit = 20): Promise<ApiResult<ReviewList>> {
    return toResult(await api.GET("/v1/products/{id}/reviews", { params: { path: { id: productId }, query: { offset, limit } } }));
  },

  /** Показать отзыв на витрине (можно закрепить первым) или скрыть; текст отзыва не меняется. */
  async moderateReview(id: string, status: "shown" | "hidden", pinned = false): Promise<ApiResult<Review>> {
    return toResult(await api.PATCH("/v1/reviews/{id}", { params: { path: { id } }, body: { status, pinned } }));
  },

  /** Документ страницы, который получила бы витрина из этих блоков; 409 — нет товаров на витрине. */
  async previewPage(id: string, blocks: Block[], nmId?: number): Promise<ApiResult<PageDocument>> {
    return toResult(await api.POST("/v1/site/pages/{id}/preview", { params: { path: { id } }, body: { blocks, nmId } }));
  },

  /** Витрина и черновики её страниц для конструктора. */
  async site(): Promise<ApiResult<Site>> {
    return toResult(await api.GET("/v1/site"));
  },

  /** Оформление витрины (цвет магазина); на витрину попадает со следующей публикацией. */
  async updateSite(theme: SiteTheme): Promise<ApiResult<Site>> {
    return toResult(await api.PATCH("/v1/site", { body: { theme } }));
  },

  /** Сохранить блоки страницы; 422 — problem.errors по блокам и полям. */
  async savePage(id: string, blocks: Block[]): Promise<ApiResult<Page>> {
    return toResult(await api.PUT("/v1/site/pages/{id}", { params: { path: { id } }, body: pageRequest(id, blocks).body }));
  },

  /** Опубликовать сохранённый черновик витрины; 422 — problem.errors по страницам и блокам. */
  async publish(): Promise<ApiResult<{ jobId: string }>> {
    return toResult(await api.POST("/v1/site/publish"));
  },

  /** Фоновая задача (публикация); 404 — чужая или нет такой. */
  async job(id: string): Promise<ApiResult<Job>> {
    return toResult(await api.GET("/v1/jobs/{id}", { params: { path: { id } } }));
  },

  /** Версии витрины, новые первыми. */
  async versions(): Promise<ApiResult<{ items: SiteVersion[] }>> {
    return toResult(await api.GET("/v1/site/versions"));
  },

  /** Версия с манифестом. */
  async version(number: number): Promise<ApiResult<SiteVersionDetail>> {
    return toResult(await api.GET("/v1/site/versions/{number}", { params: { path: { number } } }));
  },

  /** Показать на витрине эту версию. */
  async restoreVersion(number: number): Promise<ApiResult<SiteSummary>> {
    return toResult(await api.POST("/v1/site/versions/{number}/restore", { params: { path: { number } } }));
  },

  /** Снять витрину с публикации; версии остаются; 422 — нечего снимать. */
  async unpublish(): Promise<ApiResult<SiteSummary>> {
    return toResult(await api.POST("/v1/site/unpublish"));
  },

  /** Загрузить свою картинку (логотип, фон баннера); 413 — велика, 415 — не PNG, JPEG или WebP. */
  async uploadMedia(kind: MediaKind, file: Blob): Promise<ApiResult<{ file: string }>> {
    const form = new FormData();
    form.append("kind", kind);
    form.append("file", file);
    return toResult(await api.POST("/v1/media", { body: { kind, file: "" }, bodySerializer: () => form }));
  },

  /** Адрес своей картинки для превью в конструкторе (с cookie сессии). */
  mediaUrl(file: string): string {
    return `${apiBase()}/v1/media/${file}`;
  },

  /** Последний импорт карточек или отзывов (undefined — импортов ещё не было или ответ без данных). */
  async lastRun(kind: SyncRun["kind"]): Promise<SyncRun | undefined> {
    const { data } = await api.GET("/v1/sync/runs");
    return data?.items.find((r) => r.kind === kind);
  },

  /** Обновить карточки или отзывы с WB; jobId — id прогона, нового или уже идущего. */
  async sync(kind: SyncRun["kind"]): Promise<ApiResult<{ jobId: string }>> {
    return toResult(await api.POST("/v1/sync/runs", { body: { kind } }));
  },
};
