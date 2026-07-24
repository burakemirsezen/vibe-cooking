import type { FeedbackInput, Recipe, RecipeSummary } from "./types";

interface APIErrorBody {
  error?: {
    message?: string;
  };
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
    throw new Error(body.error?.message ?? response.statusText ?? "Request failed");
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

export async function saveFeedback(id: string, feedback: FeedbackInput): Promise<Recipe> {
  const result = await request<{ recipe: Recipe }>(`/api/recipes/${encodeURIComponent(id)}/feedback`, {
    method: "POST",
    body: JSON.stringify(feedback)
  });
  return result.recipe;
}
