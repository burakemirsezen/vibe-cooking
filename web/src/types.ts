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
  rating: Rating;
  notes: CookingNote[];
  image?: RecipeImage;
  createdAt: string;
  updatedAt: string;
}

export type RecipeSummary = Omit<Recipe, "steps" | "notes">;

export interface FeedbackInput {
  rating: Rating;
  note?: string;
  cookedAt?: string;
}
