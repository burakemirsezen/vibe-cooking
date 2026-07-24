import { useDeferredValue, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";

import { getRecipes } from "../api";
import { RecipeCard } from "../components/RecipeCard";
import { filterRecipes } from "../filterRecipes";
import { messages, useLocale } from "../i18n";
import type { RatingFilter, RecipeSummary } from "../types";

const ratingFilters: RatingFilter[] = ["all", "liked", "neutral", "disliked"];
const pageSize = 12;

function parseRating(value: string | null): RatingFilter {
  return ratingFilters.includes(value as RatingFilter) ? (value as RatingFilter) : "all";
}

function parsePage(value: string | null) {
  const page = Number(value);
  return Number.isInteger(page) && page > 0 ? page : 1;
}

export function ShelfPage() {
  const locale = useLocale();
  const copy = messages[locale];
  const [searchParams, setSearchParams] = useSearchParams();
  const [recipes, setRecipes] = useState<RecipeSummary[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [hasError, setHasError] = useState(false);
  const query = searchParams.get("query") ?? "";
  const rating = parseRating(searchParams.get("rating"));
  const page = parsePage(searchParams.get("page"));
  const deferredQuery = useDeferredValue(query);
  const matchingRecipes = filterRecipes(recipes, deferredQuery, rating, locale);
  const totalPages = Math.max(1, Math.ceil(matchingRecipes.length / pageSize));
  const currentPage = Math.min(page, totalPages);
  const visibleRecipes = matchingRecipes.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  useEffect(() => {
    const controller = new AbortController();
    getRecipes(controller.signal)
      .then(setRecipes)
      .catch(() => {
        if (!controller.signal.aborted) setHasError(true);
      })
      .finally(() => {
        if (!controller.signal.aborted) setIsLoading(false);
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    document.title = `${copy.shelfEyebrow} | Vibe Cooking`;
  }, [copy.shelfEyebrow]);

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
          <p className="eyebrow">{copy.shelfEyebrow}</p>
          <h1>{copy.shelfTitle}</h1>
          <p className="lede">{copy.shelfIntro}</p>
        </div>
        <div className="recipe-count" aria-label={`${matchingRecipes.length} recipes`}>
          <strong>{matchingRecipes.length}</strong>
          <span>{matchingRecipes.length === 1 ? copy.recipe : copy.recipes}</span>
        </div>
      </section>

      <section className="shelf-tools" aria-label={copy.recipeFilters}>
        <div className="search">
          <label htmlFor="recipe-search">{copy.search}</label>
          <div className="search-row">
            <input
              id="recipe-search"
              type="search"
              value={query}
              onChange={(event) => updateFilters(event.target.value, rating)}
              placeholder={copy.searchPlaceholder}
              autoComplete="off"
            />
          </div>
        </div>
        <div className="filters" aria-label={copy.ratingFilters}>
          {ratingFilters.map((filter) => (
            <button
              key={filter}
              type="button"
              aria-pressed={rating === filter}
              onClick={() => updateFilters(query, filter)}
            >
              {copy[filter]}
            </button>
          ))}
        </div>
      </section>

      {hasError ? (
        <p className="status-message status-error" role="alert">{copy.shelfLoadError}</p>
      ) : isLoading ? (
        <section className="recipe-grid loading-grid" aria-label={copy.loadingRecipes} aria-busy="true">
          {Array.from({ length: 5 }, (_, index) => <div className="recipe-skeleton" key={index} />)}
        </section>
      ) : visibleRecipes.length ? (
        <>
          <section className="recipe-grid" aria-label={copy.recipeResults}>
            {visibleRecipes.map((recipe) => <RecipeCard recipe={recipe} key={recipe.id} />)}
          </section>
          {totalPages > 1 ? (
            <nav className="pagination" aria-label={copy.recipePages}>
              <button type="button" disabled={currentPage === 1} onClick={() => updateFilters(query, rating, currentPage - 1)}>{copy.previousPage}</button>
              <span>{copy.page} {currentPage} {copy.of} {totalPages}</span>
              <button type="button" disabled={currentPage === totalPages} onClick={() => updateFilters(query, rating, currentPage + 1)}>{copy.nextPage}</button>
            </nav>
          ) : null}
        </>
      ) : (
        <section className="empty-state">
          <span className="empty-number" aria-hidden="true">00</span>
          <div>
            <h2>{copy.noRecipes}</h2>
            {query || rating !== "all" ? (
              <>
                <p>{copy.noMatches}</p>
                <button className="text-button" type="button" onClick={() => updateFilters("", "all")}>{copy.clearFilters}</button>
              </>
            ) : (
              <p>{copy.emptyShelf}</p>
            )}
          </div>
        </section>
      )}
    </>
  );
}
