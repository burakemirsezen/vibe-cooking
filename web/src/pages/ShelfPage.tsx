import { useDeferredValue, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";

import { getRecipes, type RecipeListResult } from "../api";
import { RecipeCard } from "../components/RecipeCard";
import { messages, useLocale } from "../i18n";
import type { RatingFilter, RecipeSort } from "../types";

const ratingFilters: RatingFilter[] = ["all", "liked", "neutral", "disliked", "unrated"];
const sortOptions: RecipeSort[] = ["updated", "latest-cooked", "most-cooked"];
const pageSize = 12;

function parseRating(value: string | null): RatingFilter {
  return ratingFilters.includes(value as RatingFilter) ? (value as RatingFilter) : "all";
}

function parsePage(value: string | null) {
  const page = Number(value);
  return Number.isInteger(page) && page > 0 ? page : 1;
}

function parseSort(value: string | null): RecipeSort {
  return sortOptions.includes(value as RecipeSort) ? (value as RecipeSort) : "updated";
}

export function ShelfPage() {
  const locale = useLocale();
  const copy = messages[locale];
  const [searchParams, setSearchParams] = useSearchParams();
  const [result, setResult] = useState<RecipeListResult>({ recipes: [], count: 0, page: 1, pageSize, totalPages: 0 });
  const [isLoading, setIsLoading] = useState(true);
  const [hasError, setHasError] = useState(false);
  const [loadAttempt, setLoadAttempt] = useState(0);
  const query = searchParams.get("query") ?? "";
  const rating = parseRating(searchParams.get("rating"));
  const page = parsePage(searchParams.get("page"));
  const sort = parseSort(searchParams.get("sort"));
  const deferredQuery = useDeferredValue(query);

  useEffect(() => {
    const controller = new AbortController();
    setIsLoading(true);
    setHasError(false);
    getRecipes({ locale, query: deferredQuery, rating, page, pageSize, sort }, controller.signal)
      .then((nextResult) => {
        setResult(nextResult);
        if (nextResult.count > 0 && nextResult.page !== page) {
          updateFilters(query, rating, nextResult.page, sort);
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) setHasError(true);
      })
      .finally(() => {
        if (!controller.signal.aborted) setIsLoading(false);
      });
    return () => controller.abort();
  }, [deferredQuery, loadAttempt, locale, page, rating, sort]);

  useEffect(() => {
    document.title = `${copy.shelfEyebrow} | Vibe Cooking`;
    document.querySelector('meta[name="description"]')?.setAttribute("content", copy.description);
  }, [copy.description, copy.shelfEyebrow]);

  function updateFilters(nextQuery: string, nextRating: RatingFilter, nextPage = 1, nextSort = sort) {
    const next = new URLSearchParams();
    if (nextQuery) next.set("query", nextQuery);
    if (nextRating !== "all") next.set("rating", nextRating);
    if (nextSort !== "updated") next.set("sort", nextSort);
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
        <span className="visually-hidden" role="status">{copy.recipeCount(result.count)}</span>
        <div className="recipe-count" aria-hidden="true">
          <strong>{result.count}</strong>
          <span>{result.count === 1 ? copy.recipe : copy.recipes}</span>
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
        <div className="sort-control">
          <label htmlFor="recipe-sort">{copy.sortRecipes}</label>
          <select
            id="recipe-sort"
            value={sort}
            onChange={(event) => updateFilters(query, rating, 1, event.target.value as RecipeSort)}
          >
            <option value="updated">{copy.updated}</option>
            <option value="latest-cooked">{copy.latestCooked}</option>
            <option value="most-cooked">{copy.mostCooked}</option>
          </select>
        </div>
      </section>

      {hasError ? (
        <section className="status-message status-error">
          <p role="alert">{copy.shelfLoadError}</p>
          <button className="text-button" type="button" onClick={() => setLoadAttempt((attempt) => attempt + 1)}>{copy.retry}</button>
        </section>
      ) : isLoading ? (
        <section className="recipe-grid loading-grid" aria-label={copy.loadingRecipes} aria-busy="true">
          {Array.from({ length: 5 }, (_, index) => <div className="recipe-skeleton" key={index} />)}
        </section>
      ) : result.recipes.length ? (
        <>
          <section className="recipe-grid" aria-label={copy.recipeResults}>
            {result.recipes.map((recipe) => <RecipeCard recipe={recipe} key={recipe.id} />)}
          </section>
          {result.totalPages > 1 ? (
            <nav className="pagination" aria-label={copy.recipePages}>
              <button type="button" disabled={result.page === 1} onClick={() => updateFilters(query, rating, result.page - 1, sort)}>{copy.previousPage}</button>
              <span>{copy.page} {result.page} {copy.of} {result.totalPages}</span>
              <button type="button" disabled={result.page === result.totalPages} onClick={() => updateFilters(query, rating, result.page + 1, sort)}>{copy.nextPage}</button>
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
