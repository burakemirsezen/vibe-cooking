import { useParams } from "react-router-dom";

import type { Locale, Recipe, RecipeContent, RecipeSummary } from "./types";

export const locales: Locale[] = ["en", "tr"];

export const languageTags: Record<Locale, string> = {
  en: "en-GB",
  tr: "tr-TR"
};

export const messages = {
  en: {
    home: "Vibe Cooking home",
    languages: "Language",
    description: "A public collection of recipes in English and Turkish.",
    shelfEyebrow: "Recipe shelf",
    shelfTitle: "What are we cooking?",
    shelfIntro: "Browse the recipes in the collection.",
    recipe: "recipe",
    recipes: "recipes",
    search: "Search recipes",
    searchPlaceholder: "Dish, ingredient, or tag",
    recipeFilters: "Recipe filters",
    ratingFilters: "Filter by rating",
    recipeResults: "Recipes",
    recipePages: "Recipe pages",
    all: "All",
    liked: "Liked",
    neutral: "Not rated",
    disliked: "Disliked",
    loadingRecipes: "Loading recipes",
    shelfLoadError: "The recipe shelf could not be loaded.",
    noRecipes: "No recipes found",
    noMatches: "Nothing matches those filters. Try a broader search.",
    emptyShelf: "There are no recipes on the shelf yet.",
    clearFilters: "Clear filters",
    previousPage: "Previous page",
    nextPage: "Next page",
    page: "Page",
    of: "of",
    openRecipe: "Open",
    prep: "prep",
    cook: "cook",
    serves: "Serves",
    tags: "Tags",
    back: "Back to the shelf",
    added: "Added",
    ingredients: "Ingredients",
    method: "Method",
    nutrition: "Estimated per serving",
    calories: "Calories",
    protein: "Protein",
    carbohydrates: "Carbs",
    fat: "Fat",
    fiber: "Fiber",
    cookingNotes: "Cooking notes",
    cooked: "Cooked",
    notFound: "Not found",
    error: "Error",
    notFoundTitle: "This page is not on the menu.",
    notFoundBody: "The requested page is not on the recipe shelf.",
    serviceErrorTitle: "This recipe is temporarily unavailable.",
    returnToShelf: "Return to the recipe shelf",
    loadError: "The recipe could not be loaded.",
    loadingRecipe: "Loading recipe",
    min: "min",
    hour: "hr"
  },
  tr: {
    home: "Vibe Cooking ana sayfa",
    languages: "Dil",
    description: "İngilizce ve Türkçe herkese açık tarif arşivi.",
    shelfEyebrow: "Tarif arşivi",
    shelfTitle: "Ne pişiriyoruz?",
    shelfIntro: "Arşivdeki tariflere göz atın.",
    recipe: "tarif",
    recipes: "tarif",
    search: "Tariflerde ara",
    searchPlaceholder: "Yemek, malzeme veya etiket",
    recipeFilters: "Tarif filtreleri",
    ratingFilters: "Puana göre filtrele",
    recipeResults: "Tarifler",
    recipePages: "Tarif sayfaları",
    all: "Tümü",
    liked: "Beğenildi",
    neutral: "Puanlanmadı",
    disliked: "Beğenilmedi",
    loadingRecipes: "Tarifler yükleniyor",
    shelfLoadError: "Tarif arşivi yüklenemedi.",
    noRecipes: "Tarif bulunamadı",
    noMatches: "Bu filtrelerle eşleşen tarif yok. Aramayı genişletin.",
    emptyShelf: "Arşivde henüz tarif yok.",
    clearFilters: "Filtreleri temizle",
    previousPage: "Önceki sayfa",
    nextPage: "Sonraki sayfa",
    page: "Sayfa",
    of: "/",
    openRecipe: "Tarifi aç:",
    prep: "hazırlık",
    cook: "pişirme",
    serves: "Porsiyon",
    tags: "Etiketler",
    back: "Tarif arşivine dön",
    added: "Eklendi",
    ingredients: "Malzemeler",
    method: "Yapılışı",
    nutrition: "Porsiyon başına tahmini",
    calories: "Kalori",
    protein: "Protein",
    carbohydrates: "Karbonhidrat",
    fat: "Yağ",
    fiber: "Lif",
    cookingNotes: "Pişirme notları",
    cooked: "Pişirildi",
    notFound: "Bulunamadı",
    error: "Hata",
    notFoundTitle: "Bu sayfa menüde yok.",
    notFoundBody: "İstenen sayfa tarif arşivinde bulunmuyor.",
    serviceErrorTitle: "Bu tarif şu anda görüntülenemiyor.",
    returnToShelf: "Tarif arşivine dön",
    loadError: "Tarif yüklenemedi.",
    loadingRecipe: "Tarif yükleniyor",
    min: "dk",
    hour: "sa"
  }
} as const;

export function isLocale(value: string | undefined): value is Locale {
  return value === "en" || value === "tr";
}

export function useLocale(): Locale {
  const { locale } = useParams();
  return isLocale(locale) ? locale : "en";
}

export function localizedContent(recipe: Recipe | RecipeSummary, locale: Locale): RecipeContent {
  const translated = recipe.translations?.[locale];
  if (translated) {
    return {
      ...translated,
      steps: "steps" in translated ? translated.steps : []
    };
  }
  return {
    title: recipe.title,
    summary: recipe.summary,
    ingredients: recipe.ingredients,
    steps: "steps" in recipe ? recipe.steps : [],
    tags: recipe.tags,
    imageAlt: recipe.image?.alt
  };
}
