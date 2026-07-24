import type { RatingFilter, RecipeSummary } from "./types";

export function filterRecipes(recipes: RecipeSummary[], rawQuery: string, rating: RatingFilter): RecipeSummary[] {
  const query = rawQuery.trim().toLocaleLowerCase();

  return recipes.filter((recipe) => {
    if (rating !== "all" && recipe.rating !== rating) {
      return false;
    }
    if (!query) {
      return true;
    }

    const searchable = [
      recipe.title,
      recipe.summary ?? "",
      ...(recipe.tags ?? []),
      ...recipe.ingredients.flatMap((ingredient) => [ingredient.name, ingredient.notes ?? ""])
    ]
      .join(" ")
      .toLocaleLowerCase();

    return searchable.includes(query);
  });
}
