import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes, useLocation } from "react-router-dom";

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

function recipeResult(items: RecipeSummary[], page = 1, count = items.length, totalPages = count ? Math.ceil(count / 12) : 0) {
  return { recipes: items, count, page, pageSize: 12, totalPages };
}

function CurrentLocation() {
  return <output aria-label="current location">{useLocation().search}</output>;
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("ShelfPage", () => {
  it("requests deferred URL filters from the server", async () => {
    const fetchMock = vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(JSON.stringify(recipeResult(recipes)), { status: 200 }))
      .mockResolvedValueOnce(new Response(JSON.stringify(recipeResult([recipes[1]])), { status: 200 }));
    render(<MemoryRouter><ShelfPage /></MemoryRouter>);

    await screen.findByText("Lemon chicken");
    expect(screen.getByText("Tomato pasta")).toBeTruthy();

    fireEvent.change(screen.getByLabelText("Search recipes"), { target: { value: "pasta" } });

    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(String(fetchMock.mock.calls[1][0])).toBe("/api/recipes?locale=en&query=pasta&page=1&pageSize=12&sort=updated");
    expect(await screen.findByText("Tomato pasta")).toBeTruthy();
    expect(screen.queryByText("Lemon chicken")).toBeNull();
  });

  it("renders Turkish chrome and recipe content on the Turkish route", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({
        ...recipeResult([{
          ...recipes[0],
          translations: {
            en: { title: "Lemon chicken", ingredients: [{ name: "chicken" }] },
            tr: { title: "Limonlu tavuk", ingredients: [{ name: "tavuk" }] }
          }
        }])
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
    expect(screen.getByRole("status").textContent).toBe("1 tarif");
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
    const fetchMock = vi.spyOn(globalThis, "fetch").mockImplementation((input) => {
      const secondPage = String(input).includes("page=2");
      return Promise.resolve(new Response(JSON.stringify(recipeResult(secondPage ? manyRecipes.slice(12) : manyRecipes.slice(0, 12), secondPage ? 2 : 1, 13, 2)), { status: 200 }));
    });
    render(<MemoryRouter><ShelfPage /></MemoryRouter>);

    await screen.findByText("Recipe 1");
    expect(screen.queryByText("Recipe 13")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Next page" }));

    expect(await screen.findByText("Recipe 13")).toBeTruthy();
    expect(screen.queryByText("Recipe 1")).toBeNull();
    expect(screen.getByText("Page 2 of 2")).toBeTruthy();
    expect(String(fetchMock.mock.calls[1][0])).toContain("page=2");
  });

  it("replaces an out-of-range page URL with the populated final page", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify(recipeResult([recipes[1]], 2, 13, 2)), { status: 200 })
    );
    render(
      <MemoryRouter initialEntries={["/en?page=99"]}>
        <Routes><Route path="/:locale" element={<><ShelfPage /><CurrentLocation /></>} /></Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText("Tomato pasta")).toBeTruthy();
    await waitFor(() => expect(screen.getByLabelText("current location").textContent).toBe("?page=2"));
    expect(screen.queryByText("No recipes yet")).toBeNull();
  });

  it("applies URL-backed sorting before pagination", async () => {
    const manyRecipes = Array.from({ length: 13 }, (_, index): RecipeSummary => ({
      id: String(index + 1),
      title: `Recipe ${index + 1}`,
      ingredients: [],
      rating: "neutral",
      timesCooked: index,
      createdAt: "2026-01-01T12:00:00Z",
      updatedAt: `2026-07-${String(index + 1).padStart(2, "0")}T12:00:00Z`
    }));
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify(recipeResult([...manyRecipes].reverse().slice(0, 12), 1, 13, 2)), { status: 200 })
    );

    render(
      <MemoryRouter initialEntries={["/en?sort=most-cooked"]}>
        <Routes><Route path="/:locale" element={<ShelfPage />} /></Routes>
      </MemoryRouter>
    );

    expect(await screen.findByText("Recipe 13")).toBeTruthy();
    expect(screen.queryByText("Recipe 1")).toBeNull();
    expect(screen.getByLabelText("Sort recipes")).toHaveProperty("value", "most-cooked");
  });

  it("offers a retry after a shelf request fails", async () => {
    vi.spyOn(globalThis, "fetch")
      .mockRejectedValueOnce(new TypeError("offline"))
      .mockResolvedValueOnce(new Response(JSON.stringify(recipeResult(recipes)), { status: 200 }));

    render(<MemoryRouter><ShelfPage /></MemoryRouter>);

    fireEvent.click(await screen.findByRole("button", { name: "Retry" }));

    expect(await screen.findByText("Lemon chicken")).toBeTruthy();
  });
});
