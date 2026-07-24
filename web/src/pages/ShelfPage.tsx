import { useDeferredValue, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";

import { getRecipes } from "../api";
import { RecipeCard } from "../components/RecipeCard";
import { filterRecipes } from "../filterRecipes";
import type { RatingFilter, RecipeSummary } from "../types";

const ratingFilters: Array<{ value: RatingFilter; label: string }> = [
  { value: "all", label: "All" },
  { value: "liked", label: "Liked" },
  { value: "neutral", label: "Unrated" },
  { value: "disliked", label: "Disliked" }
];
const pageSize = 12;

function parseRating(value: string | null): RatingFilter {
  return ratingFilters.some((filter) => filter.value === value) ? (value as RatingFilter) : "all";
}

function parsePage(value: string | null) {
  const page = Number(value);
  return Number.isInteger(page) && page > 0 ? page : 1;
}

export function ShelfPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [recipes, setRecipes] = useState<RecipeSummary[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");
  const query = searchParams.get("query") ?? "";
  const rating = parseRating(searchParams.get("rating"));
  const page = parsePage(searchParams.get("page"));
  const deferredQuery = useDeferredValue(query);
  const matchingRecipes = filterRecipes(recipes, deferredQuery, rating);
  const totalPages = Math.max(1, Math.ceil(matchingRecipes.length / pageSize));
  const currentPage = Math.min(page, totalPages);
  const visibleRecipes = matchingRecipes.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  useEffect(() => {
    document.title = "Recipe shelf | Vibe Cooking";
    const controller = new AbortController();
    getRecipes(controller.signal)
      .then(setRecipes)
      .catch((reason: unknown) => {
        if (!controller.signal.aborted) setError(reason instanceof Error ? reason.message : "The recipe shelf could not be loaded.");
      })
      .finally(() => {
        if (!controller.signal.aborted) setIsLoading(false);
      });
    return () => controller.abort();
  }, []);

  function updateFilters(nextQuery: string, nextRating: RatingFilter, nextPage = 1) {
    const next = new URLSearchParams();
    if (nextQuery) next.set("query", nextQuery);
    if (nextRating !== "all") next.set("rating", nextRating);
    if (nextPage > 1) next.set("page", String(nextPage));
    setSearchParams(next, { replace: true });
  }

  return (
    <>
      <section className="shelf-intro">
        <div>
          <p className="eyebrow">The working collection</p>
          <h1>What are we cooking?</h1>
          <p className="lede">The meals that made it out of the chat and onto the table.</p>
        </div>
        <div className="recipe-count" aria-label={`${matchingRecipes.length} recipes`}>
          <strong>{matchingRecipes.length}</strong>
          <span>{matchingRecipes.length === 1 ? "recipe" : "recipes"}</span>
        </div>
      </section>

      <section className="shelf-tools" aria-label="Recipe filters">
        <div className="search">
          <label htmlFor="recipe-search">Search the shelf</label>
          <div className="search-row">
            <input
              id="recipe-search"
              type="search"
              value={query}
              onChange={(event) => updateFilters(event.target.value, rating)}
              placeholder="Dish, ingredient, or tag"
              autoComplete="off"
            />
          </div>
        </div>
        <div className="filters" aria-label="Filter by rating">
          {ratingFilters.map((filter) => (
            <button
              key={filter.value}
              type="button"
              aria-pressed={rating === filter.value}
              onClick={() => updateFilters(query, filter.value)}
            >
              {filter.label}
            </button>
          ))}
        </div>
      </section>

      {error ? <p className="status-message status-error" role="alert">{error}</p> : null}
      {isLoading ? (
        <section className="recipe-grid loading-grid" aria-label="Loading recipes" aria-busy="true">
          {Array.from({ length: 5 }, (_, index) => <div className="recipe-skeleton" key={index} />)}
        </section>
      ) : visibleRecipes.length ? (
        <>
          <section className="recipe-grid" aria-label="Recipes">
            {visibleRecipes.map((recipe) => <RecipeCard recipe={recipe} key={recipe.id} />)}
          </section>
          {totalPages > 1 ? (
            <nav className="pagination" aria-label="Recipe pages">
              <button type="button" disabled={currentPage === 1} onClick={() => updateFilters(query, rating, currentPage - 1)}>Previous page</button>
              <span>Page {currentPage} of {totalPages}</span>
              <button type="button" disabled={currentPage === totalPages} onClick={() => updateFilters(query, rating, currentPage + 1)}>Next page</button>
            </nav>
          ) : null}
        </>
      ) : (
        <section className="empty-state">
          <span className="empty-number" aria-hidden="true">00</span>
          <div>
            <h2>No recipes found</h2>
            {query || rating !== "all" ? (
              <>
                <p>Nothing on the shelf matches those filters. Try a broader search.</p>
                <button className="text-button" type="button" onClick={() => updateFilters("", "all")}>Clear the filters</button>
              </>
            ) : (
              <p>Your shelf is ready. Ask your Vibe Cooking GPT for a recipe, refine it, then say "save this recipe."</p>
            )}
          </div>
        </section>
      )}
    </>
  );
}
