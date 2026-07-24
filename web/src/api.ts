import type { Recipe, RecipeSummary } from "./types";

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

export async function getRecipes(signal?: AbortSignal): Promise<RecipeSummary[]> {
  const result = await request<{ recipes: RecipeSummary[] }>("/api/recipes", { signal });
  return result.recipes;
}

export async function getRecipe(id: string, signal?: AbortSignal): Promise<Recipe> {
  const result = await request<{ recipe: Recipe }>(`/api/recipes/${encodeURIComponent(id)}`, { signal });
  return result.recipe;
}
