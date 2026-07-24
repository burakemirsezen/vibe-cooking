import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

import { App } from "./App";

afterEach(() => {
  cleanup();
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
});
