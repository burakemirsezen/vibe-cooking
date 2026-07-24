import { languageTags, localizedContent } from "./i18n";
import type { Locale, RatingFilter, RecipeSummary } from "./types";

export function filterRecipes(recipes: RecipeSummary[], rawQuery: string, rating: RatingFilter, locale: Locale): RecipeSummary[] {
  const languageTag = languageTags[locale];
  const query = rawQuery.trim().toLocaleLowerCase(languageTag);

  return recipes.filter((recipe) => {
    if (rating === "unrated" && recipe.hasRating !== false) {
      return false;
    }
    if (rating !== "all" && rating !== "unrated" && (recipe.hasRating === false || recipe.rating !== rating)) {
      return false;
    }
    if (!query) {
      return true;
    }

    const content = localizedContent(recipe, locale);
    const searchable = [
      content.title,
      content.summary ?? "",
      ...(content.tags ?? []),
      ...content.ingredients.flatMap((ingredient) => [ingredient.name, ingredient.notes ?? ""])
    ]
      .join(" ")
      .toLocaleLowerCase(languageTag);

    return searchable.includes(query);
  });
}
