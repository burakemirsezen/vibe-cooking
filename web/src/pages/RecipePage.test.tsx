import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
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
  Reflect.deleteProperty(navigator, "wakeLock");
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

  it("derives the last cooked date from the latest cooking note", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(new Response(JSON.stringify({ recipe: {
      ...recipe,
      lastCookedAt: undefined,
      notes: [
        { note: "Later", cookedAt: "2026-07-25T13:00:00Z" },
        { note: "Earlier", cookedAt: "2026-07-20T13:00:00Z" }
      ]
    } }), { status: 200 }));

    render(
      <MemoryRouter initialEntries={["/en/recipes/recipe-one"]}>
        <Routes><Route path="/:locale/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    await screen.findByRole("heading", { name: "Lemon chicken" });
    expect(screen.getByText(/Last cooked 25 Jul 2026/)).toBeTruthy();
  });

  it("scales parseable ingredient amounts and provides an ephemeral cooking checklist", async () => {
    const scalable: Recipe = {
      ...recipe,
      servings: 2,
      ingredients: [{ amount: "1 1/2", unit: "cups", name: "rice" }],
      steps: ["Rinse", "Cook"],
      translations: undefined
    };
    const release = vi.fn().mockResolvedValue(undefined);
    const request = vi.fn().mockResolvedValue({ release });
    Object.defineProperty(navigator, "wakeLock", { configurable: true, value: { request } });
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipe: scalable }), { status: 200 })
    );

    render(
      <MemoryRouter initialEntries={["/en/recipes/recipe-one"]}>
        <Routes><Route path="/:locale/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    await screen.findByRole("heading", { name: "Lemon chicken" });
    fireEvent.click(screen.getByRole("button", { name: "Increase servings" }));
    expect(screen.getByText("2.25 cups")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Start cooking" }));
    expect(screen.getAllByRole("checkbox")).toHaveLength(3);
    expect(screen.getByText("0 of 3 complete")).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: /rice/i }));
    expect(screen.getByText("1 of 3 complete")).toBeTruthy();
    await waitFor(() => expect(request).toHaveBeenCalledWith("screen"));

    fireEvent.click(screen.getByRole("button", { name: "Exit cooking mode" }));
    await waitFor(() => expect(release).toHaveBeenCalledOnce());
    expect(screen.queryAllByRole("checkbox")).toHaveLength(0);
  });

  it("preserves the originating shelf URL in back links and retries transient failures", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response("", { status: 503 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ recipe }), { status: 200 }));

    render(
      <MemoryRouter initialEntries={[{
        pathname: "/en/recipes/recipe-one",
        state: { shelf: { pathname: "/en", search: "?query=lemon&rating=liked&page=2&sort=most-cooked" } }
      }]}>
        <Routes><Route path="/:locale/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    expect((await screen.findByRole("link", { name: "Return to the recipe shelf" })).getAttribute("href"))
      .toBe("/en?query=lemon&rating=liked&page=2&sort=most-cooked");
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByRole("heading", { name: "Lemon chicken" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Back to the shelf" }).getAttribute("href"))
      .toBe("/en?query=lemon&rating=liked&page=2&sort=most-cooked");
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
});
