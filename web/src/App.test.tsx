import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

import { App } from "./App";

afterEach(() => {
  cleanup();
  document.querySelector('meta[data-test="description"]')?.remove();
  vi.restoreAllMocks();
});

describe("App localization", () => {
  it("uses the URL language for chrome, metadata, and language links", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipes: [] }), { status: 200 })
    );

    render(<MemoryRouter initialEntries={["/tr?rating=liked"]}><App /></MemoryRouter>);

    expect(await screen.findByRole("heading", { name: "Ne pişiriyoruz?" })).toBeTruthy();
    expect(document.documentElement.lang).toBe("tr");
    expect(screen.getByRole("link", { name: "Ana içeriğe geç" }).getAttribute("href")).toBe("#main-content");
    expect(document.querySelector("main")?.id).toBe("main-content");
    expect(document.querySelector("main")?.tabIndex).toBe(-1);
    expect(screen.getByRole("link", { name: "EN" }).getAttribute("href")).toBe("/en?rating=liked");
    expect(screen.queryByText("Made in conversation. Kept for dinner.")).toBeNull();
    expect(screen.queryByText("Your recipes, stored on your terms.")).toBeNull();
  });

  it("preserves old recipe links by redirecting them to English", async () => {
    const recipe = {
      id: "recipe-one",
      title: "Legacy soup",
      ingredients: [{ name: "stock" }],
      steps: ["Simmer"],
      rating: "neutral",
      notes: [],
      createdAt: "2026-07-24T12:00:00Z",
      updatedAt: "2026-07-24T12:00:00Z"
    };
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipe }), { status: 200 })
    );

    render(<MemoryRouter initialEntries={["/recipes/recipe-one?query=soup#method"]}><App /></MemoryRouter>);

    expect(await screen.findByRole("heading", { name: "Legacy soup" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Back to the shelf" }).getAttribute("href")).toBe("/en");
    expect(screen.getByRole("link", { name: "TR" }).getAttribute("href")).toBe("/tr/recipes/recipe-one?query=soup#method");
  });

  it("localizes preserved shelf state when switching language on a recipe", async () => {
    const recipe = {
      id: "recipe-one",
      title: "Soup",
      ingredients: [],
      steps: [],
      translations: {
        en: { title: "Soup", ingredients: [], steps: [] },
        tr: { title: "Çorba", ingredients: [], steps: [] }
      },
      rating: "neutral",
      notes: [],
      createdAt: "2026-07-24T12:00:00Z",
      updatedAt: "2026-07-24T12:00:00Z"
    };
    vi.spyOn(globalThis, "fetch").mockResolvedValue(
      new Response(JSON.stringify({ recipe }), { status: 200 })
    );

    render(<MemoryRouter initialEntries={[{
      pathname: "/en/recipes/recipe-one",
      state: { shelf: { pathname: "/en", search: "?query=soup&sort=updated" } }
    }]}><App /></MemoryRouter>);

    await screen.findByRole("heading", { name: "Soup" });
    fireEvent.click(screen.getByRole("link", { name: "TR" }));

    expect(await screen.findByRole("heading", { name: "Çorba" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Tarif arşivine dön" }).getAttribute("href"))
      .toBe("/tr?query=soup&sort=updated");
  });

  it("carries the complete shelf URL from a card into the recipe back link", async () => {
    const recipe = {
      id: "recipe-one",
      title: "Soup",
      ingredients: [],
      steps: [],
      rating: "neutral",
      hasRating: true,
      notes: [],
      createdAt: "2026-07-24T12:00:00Z",
      updatedAt: "2026-07-24T12:00:00Z"
    };
    vi.spyOn(globalThis, "fetch").mockImplementation((input) => Promise.resolve(
      new Response(JSON.stringify(String(input).startsWith("/api/recipes?")
        ? { recipes: [recipe], count: 1, page: 2, pageSize: 12, totalPages: 2 }
        : { recipe }), { status: 200 })
    ));

    render(<MemoryRouter initialEntries={["/en?query=soup&rating=neutral&page=2&sort=latest-cooked"]}><App /></MemoryRouter>);

    fireEvent.click(await screen.findByRole("link", { name: "Soup" }));

    expect((await screen.findByRole("link", { name: "Back to the shelf" })).getAttribute("href"))
      .toBe("/en?query=soup&rating=neutral&page=2&sort=latest-cooked");
  });

  it("resets localized metadata on an error page", async () => {
    const meta = document.createElement("meta");
    meta.name = "description";
    meta.dataset.test = "description";
    document.head.append(meta);

    render(<MemoryRouter initialEntries={["/tr/missing"]}><App /></MemoryRouter>);

    expect(await screen.findByRole("heading", { name: "Bu sayfa menüde yok." })).toBeTruthy();
    expect(document.title).toBe("Bulunamadı | Vibe Cooking");
    expect(meta.content).toBe("İstenen sayfa tarif arşivinde bulunmuyor.");
  });
});
