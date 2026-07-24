export type Rating = "liked" | "neutral" | "disliked";
export type RatingFilter = Rating | "all";

export interface Ingredient {
  amount?: string;
  unit?: string;
  name: string;
  notes?: string;
}

export interface RecipeImage {
  filename: string;
  alt: string;
  sourceType: "generated" | "uploaded";
  sourceUrl?: string;
  creator?: string;
  license?: string;
  licenseUrl?: string;
}

export interface CookingNote {
  note: string;
  cookedAt: string;
}

export type Locale = "en" | "tr";

export interface RecipeContent {
  title: string;
  summary?: string;
  ingredients: Ingredient[];
  steps: string[];
  tags?: string[];
  imageAlt?: string;
}

export interface RecipeTranslations {
  en: RecipeContent;
  tr: RecipeContent;
}

export type RecipeSummaryContent = Omit<RecipeContent, "steps">;

export interface RecipeSummaryTranslations {
  en: RecipeSummaryContent;
  tr: RecipeSummaryContent;
}

export interface Nutrition {
  caloriesKcal: number;
  proteinGrams: number;
  carbohydrateGrams: number;
  fatGrams: number;
  fiberGrams: number;
}

export interface Recipe {
  id: string;
  title: string;
  summary?: string;
  servings?: number;
  prepTimeMinutes?: number;
  cookTimeMinutes?: number;
  ingredients: Ingredient[];
  steps: string[];
  tags?: string[];
  translations?: RecipeTranslations;
  nutritionPerServing?: Nutrition;
  rating: Rating;
  notes: CookingNote[];
  image?: RecipeImage;
  createdAt: string;
  updatedAt: string;
}

export type RecipeSummary = Omit<Recipe, "steps" | "notes" | "translations"> & {
  translations?: RecipeSummaryTranslations;
};
