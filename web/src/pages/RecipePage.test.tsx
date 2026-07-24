import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes } from "react-router-dom";

import type { Recipe } from "../types";
import { RecipePage } from "./RecipePage";

const recipe: Recipe = {
  id: "recipe-one",
  title: "Lemon chicken",
  ingredients: [{ name: "chicken" }],
  steps: ["Cook the chicken"],
  translations: {
    en: { title: "Lemon chicken", ingredients: [{ name: "chicken" }], steps: ["Cook the chicken"] },
    tr: { title: "Limonlu tavuk", ingredients: [{ name: "tavuk" }], steps: ["Tavuğu pişirin"] }
  },
  nutritionPerServing: {
    caloriesKcal: 420,
    proteinGrams: 38.5,
    carbohydrateGrams: 12,
    fatGrams: 24,
    fiberGrams: 2
  },
  rating: "liked",
  notes: [{ note: "Biraz daha limon ekle", cookedAt: "2026-07-24T13:00:00Z" }],
  createdAt: "2026-07-24T12:00:00Z",
  updatedAt: "2026-07-24T13:00:00Z"
};

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("RecipePage", () => {
  it("renders Turkish content, nutrition, and notes without browser mutations", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipe }), { status: 200 })
    );

    render(
      <MemoryRouter initialEntries={["/tr/recipes/recipe-one"]}>
        <Routes><Route path="/:locale/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    expect(await screen.findByRole("heading", { name: "Limonlu tavuk" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Porsiyon başına tahmini" })).toBeTruthy();
    expect(screen.getByText("420 kcal")).toBeTruthy();
    expect(screen.getByText("38,5 g")).toBeTruthy();
    expect(screen.getByText("12 g")).toBeTruthy();
    expect(screen.getByText("24 g")).toBeTruthy();
    expect(screen.getByText("2 g")).toBeTruthy();
    expect(screen.getByText("Biraz daha limon ekle")).toBeTruthy();
    expect(screen.queryByRole("form")).toBeNull();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("falls back to legacy content when a Turkish translation is unavailable", async () => {
    const legacy: Recipe = {
      id: "legacy",
      title: "Legacy soup",
      summary: "Old but readable",
      ingredients: [{ name: "stock" }],
      steps: ["Simmer"],
      rating: "neutral",
      notes: [],
      createdAt: "2026-07-24T12:00:00Z",
      updatedAt: "2026-07-24T12:00:00Z"
    };
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipe: legacy }), { status: 200 })
    );

    render(
      <MemoryRouter initialEntries={["/tr/recipes/legacy"]}>
        <Routes><Route path="/:locale/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    expect(await screen.findByRole("heading", { name: "Legacy soup" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Malzemeler" })).toBeTruthy();
    expect(screen.getByText("stock")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Porsiyon başına tahmini" })).toBeNull();
  });
});
