import type { Locale, RatingFilter, Recipe, RecipeSort, RecipeSummary } from "./types";

interface APIErrorBody {
  error?: {
    message?: string;
  };
}

export class APIRequestError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      Accept: "application/json",
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...init?.headers
    }
  });

  if (!response.ok) {
    let body: APIErrorBody = {};
    try {
      body = (await response.json()) as APIErrorBody;
    } catch {
      // The status text remains a useful fallback for non-JSON proxy errors.
    }
    throw new APIRequestError(body.error?.message ?? response.statusText ?? "Request failed", response.status);
  }

  return (await response.json()) as T;
}

export interface RecipeListResult {
  recipes: RecipeSummary[];
  count: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

interface RecipeListQuery {
  locale: Locale;
  query: string;
  rating: RatingFilter;
  page: number;
  pageSize: number;
  sort: RecipeSort;
}

export async function getRecipes(query: RecipeListQuery, signal?: AbortSignal): Promise<RecipeListResult> {
  const search = new URLSearchParams({ locale: query.locale });
  if (query.query) search.set("query", query.query);
  if (query.rating !== "all") search.set("rating", query.rating);
  search.set("page", String(query.page));
  search.set("pageSize", String(query.pageSize));
  search.set("sort", query.sort);
  return request<RecipeListResult>(`/api/recipes?${search}`, { signal });
}

export async function getRecipe(id: string, signal?: AbortSignal): Promise<Recipe> {
  const result = await request<{ recipe: Recipe }>(`/api/recipes/${encodeURIComponent(id)}`, { signal });
  return result.recipe;
}
