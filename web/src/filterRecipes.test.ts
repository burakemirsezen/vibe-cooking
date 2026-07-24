import { describe, expect, it } from "vitest";

import type { RecipeSummary } from "./types";
import { filterRecipes } from "./filterRecipes";

const recipes: RecipeSummary[] = [
  {
    id: "one",
    title: "Lemon chicken",
    summary: "A quick skillet dinner",
    ingredients: [{ name: "chicken thighs" }, { name: "lemon" }],
    tags: ["quick"],
    rating: "liked",
    createdAt: "2026-07-24T12:00:00Z",
    updatedAt: "2026-07-24T12:00:00Z"
  },
  {
    id: "two",
    title: "Tomato pasta",
    ingredients: [{ name: "spaghetti" }, { name: "tomatoes" }],
    tags: ["vegetarian"],
    rating: "neutral",
    createdAt: "2026-07-23T12:00:00Z",
    updatedAt: "2026-07-23T12:00:00Z"
  }
];

describe("filterRecipes", () => {
  it("matches title, ingredients, summary, and tags without case sensitivity", () => {
    expect(filterRecipes(recipes, "LEMON", "all", "en").map((recipe) => recipe.id)).toEqual(["one"]);
    expect(filterRecipes(recipes, "spaghetti", "all", "en").map((recipe) => recipe.id)).toEqual(["two"]);
    expect(filterRecipes(recipes, "skillet", "all", "en").map((recipe) => recipe.id)).toEqual(["one"]);
    expect(filterRecipes(recipes, "vegetarian", "all", "en").map((recipe) => recipe.id)).toEqual(["two"]);
  });

  it("combines text and rating filters", () => {
    expect(filterRecipes(recipes, "chicken", "liked", "en").map((recipe) => recipe.id)).toEqual(["one"]);
    expect(filterRecipes(recipes, "chicken", "neutral", "en")).toEqual([]);
  });

  it("distinguishes an explicit neutral rating from an unrated recipe", () => {
    const ratedNeutral = { ...recipes[1], hasRating: true };
    const unrated = { ...recipes[1], id: "unrated", hasRating: false };

    expect(filterRecipes([ratedNeutral, unrated], "", "neutral", "en").map((recipe) => recipe.id)).toEqual(["two"]);
    expect(filterRecipes([ratedNeutral, unrated], "", "unrated", "en").map((recipe) => recipe.id)).toEqual(["unrated"]);
  });

  it("searches only the selected translation with Turkish casing", () => {
    const bilingual: RecipeSummary = {
      ...recipes[0],
      translations: {
        en: { title: "Rice pudding", ingredients: [{ name: "rice" }] },
        tr: { title: "Fırın sütlaç", ingredients: [{ name: "pirinç" }] }
      }
    };

    expect(filterRecipes([bilingual], "FIRIN", "all", "tr")).toHaveLength(1);
    expect(filterRecipes([bilingual], "rice", "all", "tr")).toHaveLength(0);
    expect(filterRecipes([bilingual], "rice", "all", "en")).toHaveLength(1);
  });
});
