import { describe, expect, it } from "vitest";

import { scaleAmount, sortRecipes } from "./recipeQoL";
import type { RecipeSummary } from "./types";

const recipes: RecipeSummary[] = [
  {
    id: "older-favourite",
    title: "Older favourite",
    ingredients: [],
    rating: "liked",
    timesCooked: 8,
    lastCookedAt: "2026-06-01T12:00:00Z",
    createdAt: "2026-01-01T12:00:00Z",
    updatedAt: "2026-07-01T12:00:00Z"
  },
  {
    id: "recently-cooked",
    title: "Recently cooked",
    ingredients: [],
    rating: "neutral",
    timesCooked: 2,
    lastCookedAt: "2026-07-20T12:00:00Z",
    createdAt: "2026-02-01T12:00:00Z",
    updatedAt: "2026-06-01T12:00:00Z"
  },
  {
    id: "recently-updated",
    title: "Recently updated",
    ingredients: [],
    rating: "neutral",
    timesCooked: 0,
    createdAt: "2026-03-01T12:00:00Z",
    updatedAt: "2026-07-23T12:00:00Z"
  }
];

describe("sortRecipes", () => {
  it("sorts by updated date, latest cooked date, or cook count without mutating the shelf", () => {
    expect(sortRecipes(recipes, "updated").map((recipe) => recipe.id)).toEqual([
      "recently-updated",
      "older-favourite",
      "recently-cooked"
    ]);
    expect(sortRecipes(recipes, "latest-cooked").map((recipe) => recipe.id)).toEqual([
      "recently-cooked",
      "older-favourite",
      "recently-updated"
    ]);
    expect(sortRecipes(recipes, "most-cooked").map((recipe) => recipe.id)).toEqual([
      "older-favourite",
      "recently-cooked",
      "recently-updated"
    ]);
    expect(recipes.map((recipe) => recipe.id)).toEqual(["older-favourite", "recently-cooked", "recently-updated"]);
  });
});

describe("scaleAmount", () => {
  it.each([
    ["2", 1.5, "3"],
    ["1.5", 2, "3"],
    [".5", 3, "1.5"],
    ["1/2", 3, "1.5"],
    ["1 1/2", 2, "3"]
  ])("scales %s by %s", (amount, multiplier, expected) => {
    expect(scaleAmount(amount, multiplier)).toBe(expected);
  });

  it("leaves ranges and descriptive amounts untouched", () => {
    expect(scaleAmount("1-2", 2)).toBe("1-2");
    expect(scaleAmount("to taste", 3)).toBe("to taste");
  });
});
