import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes } from "react-router-dom";

import type { RecipeSummary } from "../types";
import { ShelfPage } from "./ShelfPage";

const recipes: RecipeSummary[] = [
  {
    id: "one",
    title: "Lemon chicken",
    ingredients: [{ name: "chicken" }],
    rating: "liked",
    createdAt: "2026-07-24T12:00:00Z",
    updatedAt: "2026-07-24T12:00:00Z"
  },
  {
    id: "two",
    title: "Tomato pasta",
    ingredients: [{ name: "tomatoes" }],
    rating: "neutral",
    createdAt: "2026-07-24T12:00:00Z",
    updatedAt: "2026-07-24T12:00:00Z"
  }
];

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("ShelfPage", () => {
  it("filters the loaded shelf immediately without another request", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipes }), {
        status: 200,
        headers: { "Content-Type": "application/json" }
      })
    );
    render(<MemoryRouter><ShelfPage /></MemoryRouter>);

    await screen.findByText("Lemon chicken");
    expect(screen.getByText("Tomato pasta")).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Search recipes"), { target: { value: "pasta" } });

    expect(screen.queryByText("Lemon chicken")).toBeNull();
    expect(screen.getByText("Tomato pasta")).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("renders Turkish chrome and recipe content on the Turkish route", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({
        recipes: [{
          ...recipes[0],
          translations: {
            en: { title: "Lemon chicken", ingredients: [{ name: "chicken" }], steps: ["Cook"] },
            tr: { title: "Limonlu tavuk", ingredients: [{ name: "tavuk" }], steps: ["Pişirin"] }
          }
        }]
      }), { status: 200, headers: { "Content-Type": "application/json" } })
    );
    render(
      <MemoryRouter initialEntries={["/tr"]}>
        <Routes><Route path="/:locale" element={<ShelfPage />} /></Routes>
      </MemoryRouter>
    );

    expect(await screen.findByRole("heading", { name: "Ne pişiriyoruz?" })).toBeTruthy();
    expect(screen.getByText("Limonlu tavuk")).toBeTruthy();
    expect(screen.queryByText("Lemon chicken")).toBeNull();
    expect(screen.getByLabelText("Tariflerde ara")).toBeTruthy();
  });

  it("paginates filtered recipes in groups of twelve", async () => {
    const manyRecipes = Array.from({ length: 13 }, (_, index): RecipeSummary => ({
      id: String(index + 1),
      title: `Recipe ${index + 1}`,
      ingredients: [{ name: "ingredient" }],
      rating: "neutral",
      createdAt: "2026-07-24T12:00:00Z",
      updatedAt: "2026-07-24T12:00:00Z"
    }));
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipes: manyRecipes }), {
        status: 200,
        headers: { "Content-Type": "application/json" }
      })
    );
    render(<MemoryRouter><ShelfPage /></MemoryRouter>);

    await screen.findByText("Recipe 1");
    expect(screen.queryByText("Recipe 13")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Next page" }));

    expect(screen.queryByText("Recipe 1")).toBeNull();
    expect(screen.getByText("Recipe 13")).toBeTruthy();
    expect(screen.getByText("Page 2 of 2")).toBeTruthy();
  });
});
