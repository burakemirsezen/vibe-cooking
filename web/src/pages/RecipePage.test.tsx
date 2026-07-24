import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter, Route, Routes } from "react-router-dom";

import type { Recipe } from "../types";
import { RecipePage } from "./RecipePage";

const recipe: Recipe = {
  id: "recipe-one",
  title: "Lemon chicken",
  ingredients: [{ name: "chicken" }],
  steps: ["Cook the chicken"],
  rating: "neutral",
  notes: [],
  createdAt: "2026-07-24T12:00:00Z",
  updatedAt: "2026-07-24T12:00:00Z"
};

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("RecipePage", () => {
  it("shows feedback optimistically and reconciles the saved recipe", async () => {
    let finishSave: (response: Response) => void = () => undefined;
    const pendingSave = new Promise<Response>((resolve) => {
      finishSave = resolve;
    });
    vi.spyOn(globalThis, "fetch")
      .mockResolvedValueOnce(new Response(JSON.stringify({ recipe }), { status: 200 }))
      .mockImplementationOnce(() => pendingSave);

    render(
      <MemoryRouter initialEntries={["/recipes/recipe-one"]}>
        <Routes><Route path="/recipes/:id" element={<RecipePage />} /></Routes>
      </MemoryRouter>
    );

    await screen.findByRole("heading", { name: "Lemon chicken" });
    fireEvent.click(screen.getByLabelText("Liked"));
    fireEvent.change(screen.getByLabelText("Note for next time"), { target: { value: "Double the sauce" } });
    fireEvent.click(screen.getByRole("button", { name: "Save verdict" }));

    expect(screen.getAllByText("Double the sauce")).toHaveLength(2);
    expect(screen.getByRole("button", { name: "Saving..." })).toBeTruthy();

    finishSave(new Response(JSON.stringify({
      recipe: {
        ...recipe,
        rating: "liked",
        notes: [{ note: "Double the sauce", cookedAt: "2026-07-24T13:00:00Z" }],
        updatedAt: "2026-07-24T13:00:00Z"
      }
    }), { status: 200 }));

    expect(await screen.findByText("Verdict saved.")).toBeTruthy();
    expect(screen.getAllByText("Double the sauce")).toHaveLength(1);
  });
});
