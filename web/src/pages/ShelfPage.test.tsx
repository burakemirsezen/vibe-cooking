import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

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

    fireEvent.change(screen.getByLabelText("Search the shelf"), { target: { value: "pasta" } });

    expect(screen.queryByText("Lemon chicken")).toBeNull();
    expect(screen.getByText("Tomato pasta")).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
