import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useParams } from "react-router-dom";

import { APIRequestError, getRecipe } from "../api";
import { RatingBadge } from "../components/RatingBadge";
import { formatDate, formatMinutes, formatNumber, recipeInitial } from "../format";
import { localizedContent, messages, useLocale } from "../i18n";
import { shelfDestination } from "../navigationState";
import { scaleAmount } from "../recipeQoL";
import type { Recipe } from "../types";

interface ScreenWakeLock {
  release: () => Promise<void>;
}

export function RecipePage() {
  const { id = "" } = useParams();
  const locale = useLocale();
  const copy = messages[locale];
  const location = useLocation();
  const [recipe, setRecipe] = useState<Recipe | null>(null);
  const [loadErrorStatus, setLoadErrorStatus] = useState<number | null>(null);
  const [loadAttempt, setLoadAttempt] = useState(0);
  const [targetServings, setTargetServings] = useState<number | null>(null);
  const [isCooking, setIsCooking] = useState(false);
  const [completedItems, setCompletedItems] = useState<Set<string>>(new Set());
  const wakeLock = useRef<ScreenWakeLock | null>(null);
  const shelfTo = shelfDestination(location.state, locale);

  useEffect(() => {
    const controller = new AbortController();
    setRecipe(null);
    setLoadErrorStatus(null);
    setIsCooking(false);
    setCompletedItems(new Set());
    getRecipe(id, controller.signal)
      .then((nextRecipe) => {
        setRecipe(nextRecipe);
        setTargetServings(nextRecipe.servings ?? null);
      })
      .catch((reason: unknown) => {
        if (!controller.signal.aborted) setLoadErrorStatus(reason instanceof APIRequestError ? reason.status : 0);
      });
    return () => controller.abort();
  }, [id, loadAttempt]);

  useEffect(() => {
    const description = document.querySelector('meta[name="description"]');
    if (recipe) {
      const content = localizedContent(recipe, locale);
      document.title = `${content.title} | Vibe Cooking`;
      description?.setAttribute("content", content.summary ?? copy.description);
    } else if (loadErrorStatus !== null) {
      document.title = `${loadErrorStatus === 404 ? copy.notFound : copy.error} | Vibe Cooking`;
      description?.setAttribute("content", loadErrorStatus === 404 ? copy.notFoundBody : copy.loadError);
    } else {
      document.title = `${copy.loadingRecipe} | Vibe Cooking`;
      description?.setAttribute("content", copy.description);
    }
  }, [copy, loadErrorStatus, locale, recipe]);

  useEffect(() => {
    if (!isCooking) return;
    let cancelled = false;
    const wakeLockManager = (navigator as Navigator & {
      wakeLock?: { request: (type: "screen") => Promise<ScreenWakeLock> };
    }).wakeLock;
    let requestPending = false;

    async function requestWakeLock() {
      if (!wakeLockManager || document.visibilityState !== "visible" || wakeLock.current || requestPending) return;
      requestPending = true;
      try {
        const lock = await wakeLockManager.request("screen");
        if (cancelled || document.visibilityState !== "visible" || wakeLock.current) await lock.release();
        else wakeLock.current = lock;
      } catch {
        // Cooking mode remains useful when wake lock is unsupported or denied.
      } finally {
        requestPending = false;
      }
    }

    function releaseWakeLock() {
      const lock = wakeLock.current;
      wakeLock.current = null;
      void lock?.release().catch(() => undefined);
    }

    function handleVisibilityChange() {
      if (document.visibilityState === "visible") void requestWakeLock();
      else releaseWakeLock();
    }

    void requestWakeLock();
    document.addEventListener("visibilitychange", handleVisibilityChange);
    return () => {
      cancelled = true;
      document.removeEventListener("visibilitychange", handleVisibilityChange);
      releaseWakeLock();
    };
  }, [isCooking]);

  function retry() {
    setLoadAttempt((attempt) => attempt + 1);
  }

  function toggleCompleted(key: string) {
    setCompletedItems((current) => {
      const next = new Set(current);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });
  }

  if (loadErrorStatus !== null) return <ErrorState status={loadErrorStatus} shelfTo={shelfTo} onRetry={retry} />;
  if (!recipe) return <div className="recipe-loading" aria-label={copy.loadingRecipe} aria-busy="true" />;

  const content = localizedContent(recipe, locale);
  const nutrition = recipe.nutritionPerServing;
  const servingMultiplier = recipe.servings && targetServings ? targetServings / recipe.servings : 1;
  const checklistTotal = content.ingredients.length + content.steps.length;
  const lastCookedAt = recipe.lastCookedAt ?? recipe.notes.reduce<string | undefined>((latest, note) => {
    const cookedAt = Date.parse(note.cookedAt);
    return !Number.isNaN(cookedAt) && (!latest || cookedAt > Date.parse(latest)) ? note.cookedAt : latest;
  }, undefined);

  return (
    <article className={`recipe-page${isCooking ? " cooking-mode" : ""}`}>
      <div className="recipe-topbar">
        <Link className="back-link" to={shelfTo}>{copy.back}</Link>
        <button className="cooking-toggle" type="button" aria-pressed={isCooking} onClick={() => setIsCooking((active) => !active)}>
          {isCooking ? copy.exitCooking : copy.startCooking}
        </button>
      </div>
      {isCooking ? (
        <section className="cooking-progress" aria-label={copy.cookingMode}>
          <strong>{copy.cookingMode}</strong>
          <progress value={completedItems.size} max={Math.max(checklistTotal, 1)} />
          <span aria-live="polite">{copy.cookingProgress(completedItems.size, checklistTotal)}</span>
        </section>
      ) : null}
      <header className="recipe-hero">
        <div className="recipe-heading">
          <div className="recipe-kicker">
            <RatingBadge rating={recipe.rating} hasRating={recipe.hasRating} />
            <span>{copy.added} {formatDate(recipe.createdAt, locale)}</span>
            {lastCookedAt ? <span>{copy.lastCooked} {formatDate(lastCookedAt, locale)}</span> : null}
          </div>
          <h1>{content.title}</h1>
          {content.summary ? <p className="recipe-summary">{content.summary}</p> : null}
          <dl className="recipe-facts">
            {targetServings ? <div><dt>{copy.serves}</dt><dd>{targetServings}</dd></div> : null}
            {recipe.prepTimeMinutes ? <div><dt>{copy.prep}</dt><dd>{formatMinutes(recipe.prepTimeMinutes, locale)}</dd></div> : null}
            {recipe.cookTimeMinutes ? <div><dt>{copy.cook}</dt><dd>{formatMinutes(recipe.cookTimeMinutes, locale)}</dd></div> : null}
          </dl>
          {recipe.servings && targetServings ? (
            <div className="serving-scaler" aria-label={copy.serves}>
              <button type="button" aria-label={copy.decreaseServings} disabled={targetServings <= 1} onClick={() => setTargetServings((servings) => Math.max(1, (servings ?? 1) - 1))}>-</button>
              <output aria-live="polite">{targetServings}</output>
              <button type="button" aria-label={copy.increaseServings} onClick={() => setTargetServings((servings) => (servings ?? recipe.servings ?? 1) + 1)}>+</button>
            </div>
          ) : null}
          {content.tags?.length ? (
            <ul className="tag-list" aria-label={copy.tags}>
              {content.tags.map((tag) => <li key={tag}>{tag}</li>)}
            </ul>
          ) : null}
        </div>
        <div className="hero-image">
          {recipe.image ? (
            <picture>
              {recipe.image.thumbnailFilename ? <source media="(max-width: 54rem)" srcSet={`/media/${recipe.id}/${recipe.image.thumbnailFilename}`} /> : null}
              <img src={`/media/${recipe.id}/${recipe.image.filename}`} alt={content.imageAlt || recipe.image.alt || content.title} />
            </picture>
          ) : (
            <span className="hero-placeholder" aria-hidden="true">{recipeInitial(content.title, locale)}</span>
          )}
        </div>
      </header>

      {nutrition ? (
        <section className="nutrition" aria-labelledby="nutrition-title">
          <h2 id="nutrition-title">{copy.nutrition}</h2>
          <dl>
            <NutritionFact label={copy.calories} value={`${formatNumber(nutrition.caloriesKcal, locale)} kcal`} />
            <NutritionFact label={copy.protein} value={`${formatNumber(nutrition.proteinGrams, locale)} g`} />
            <NutritionFact label={copy.carbohydrates} value={`${formatNumber(nutrition.carbohydrateGrams, locale)} g`} />
            <NutritionFact label={copy.fat} value={`${formatNumber(nutrition.fatGrams, locale)} g`} />
            <NutritionFact label={copy.fiber} value={`${formatNumber(nutrition.fiberGrams, locale)} g`} />
          </dl>
        </section>
      ) : null}

      <div className="recipe-content">
        <section className="ingredients" aria-labelledby="ingredients-title">
          <h2 id="ingredients-title">{copy.ingredients}</h2>
          <ul>
            {content.ingredients.map((ingredient, index) => {
              const amount = scaleAmount(ingredient.amount, servingMultiplier);
              const prefix = [amount, ingredient.unit].filter(Boolean).join(" ");
              const itemKey = `ingredient-${index}`;
              return (
                <li className={completedItems.has(itemKey) ? "is-complete" : undefined} key={`${ingredient.name}-${index}`}>
                  {isCooking ? (
                    <input
                      type="checkbox"
                      checked={completedItems.has(itemKey)}
                      aria-label={[prefix, ingredient.name, ingredient.notes].filter(Boolean).join(" ")}
                      onChange={() => toggleCompleted(itemKey)}
                    />
                  ) : null}
                  {prefix ? <strong>{prefix}</strong> : <span />}
                  <span>{ingredient.name}{ingredient.notes ? <small> {ingredient.notes}</small> : null}</span>
                </li>
              );
            })}
          </ul>
        </section>

        <section className="method" aria-labelledby="method-title">
          <h2 id="method-title">{copy.method}</h2>
          <ol>{content.steps.map((step, index) => {
            const itemKey = `step-${index}`;
            return (
              <li className={completedItems.has(itemKey) ? "is-complete" : undefined} key={index}>
                {isCooking ? (
                  <input
                    type="checkbox"
                    checked={completedItems.has(itemKey)}
                    aria-label={`${copy.method} ${index + 1}: ${step}`}
                    onChange={() => toggleCompleted(itemKey)}
                  />
                ) : null}
                <p>{step}</p>
              </li>
            );
          })}</ol>
        </section>
      </div>

      {recipe.notes.length ? (
        <section className="notes-section" aria-labelledby="notes-title">
          <h2 id="notes-title">{copy.cookingNotes}</h2>
          <div className="cooking-notes">
            {recipe.notes.map((note, index) => (
              <blockquote key={`${note.cookedAt}-${index}`}>
                <p>{note.note}</p>
                <footer>{copy.cooked} {formatDate(note.cookedAt, locale)}</footer>
              </blockquote>
            ))}
          </div>
        </section>
      ) : null}
    </article>
  );
}

function NutritionFact({ label, value }: { label: string; value: string }) {
  return <div><dt>{label}</dt><dd>{value}</dd></div>;
}

function ErrorState({ status, shelfTo, onRetry }: { status: number; shelfTo: ReturnType<typeof shelfDestination>; onRetry: () => void }) {
  const locale = useLocale();
  const copy = messages[locale];
  return (
    <section className="error-state">
      <p className="eyebrow">{status === 404 ? copy.notFound : copy.error}</p>
      <h1>{status === 404 ? copy.notFoundTitle : copy.serviceErrorTitle}</h1>
      <p role="alert">{status === 404 ? copy.notFoundBody : copy.loadError}</p>
      <div className="error-actions">
        {status !== 404 ? <button className="text-button" type="button" onClick={onRetry}>{copy.retry}</button> : null}
        <Link className="text-link" to={shelfTo}>{copy.returnToShelf}</Link>
      </div>
    </section>
  );
}
