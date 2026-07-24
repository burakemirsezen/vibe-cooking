import type { RecipeSort, RecipeSummary } from "./types";

export function sortRecipes(recipes: RecipeSummary[], sort: RecipeSort): RecipeSummary[] {
  return [...recipes].sort((left, right) => {
    if (sort === "most-cooked") {
      return (right.timesCooked ?? 0) - (left.timesCooked ?? 0)
        || timestamp(right.lastCookedAt) - timestamp(left.lastCookedAt)
        || timestamp(right.updatedAt) - timestamp(left.updatedAt);
    }
    if (sort === "latest-cooked") {
      return timestamp(right.lastCookedAt) - timestamp(left.lastCookedAt)
        || timestamp(right.updatedAt) - timestamp(left.updatedAt);
    }
    return timestamp(right.updatedAt) - timestamp(left.updatedAt);
  });
}

export function scaleAmount(amount: string | undefined, multiplier: number): string | undefined {
  if (!amount || multiplier === 1) return amount;
  const value = parseAmount(amount);
  if (value === null) return amount;
  return String(Number((value * multiplier).toFixed(2)));
}

function timestamp(value: string | undefined): number {
  if (!value) return 0;
  const parsed = Date.parse(value);
  return Number.isNaN(parsed) ? 0 : parsed;
}

function parseAmount(amount: string): number | null {
  const match = amount.trim().match(/^(?:(\d+)\s+)?(\d+)(?:\/(\d+))?$|^(?:\d+(?:\.\d+)?|\.\d+)$/);
  if (!match) return null;
  if (!match[3]) return Number(amount);
  const denominator = Number(match[3]);
  if (!denominator) return null;
  return Number(match[1] ?? 0) + Number(match[2]) / denominator;
}
