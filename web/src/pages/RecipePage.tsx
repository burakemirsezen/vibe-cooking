import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";

import { APIRequestError, getRecipe } from "../api";
import { RatingBadge } from "../components/RatingBadge";
import { formatDate, formatMinutes, formatNumber, recipeInitial } from "../format";
import { localizedContent, messages, useLocale } from "../i18n";
import type { Recipe } from "../types";

export function RecipePage() {
  const { id = "" } = useParams();
  const locale = useLocale();
  const copy = messages[locale];
  const [recipe, setRecipe] = useState<Recipe | null>(null);
  const [loadErrorStatus, setLoadErrorStatus] = useState<number | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    setRecipe(null);
    setLoadErrorStatus(null);
    getRecipe(id, controller.signal)
      .then(setRecipe)
      .catch((reason: unknown) => {
        if (!controller.signal.aborted) setLoadErrorStatus(reason instanceof APIRequestError ? reason.status : 0);
      });
    return () => controller.abort();
  }, [id]);

  useEffect(() => {
    if (recipe) document.title = `${localizedContent(recipe, locale).title} | Vibe Cooking`;
  }, [locale, recipe]);

  if (loadErrorStatus !== null) return <ErrorState status={loadErrorStatus} />;
  if (!recipe) return <div className="recipe-loading" aria-label={copy.loadingRecipe} aria-busy="true" />;

  const content = localizedContent(recipe, locale);
  const nutrition = recipe.nutritionPerServing;

  return (
    <article className="recipe-page">
      <Link className="back-link" to={`/${locale}`}>{copy.back}</Link>
      <header className="recipe-hero">
        <div className="recipe-heading">
          <div className="recipe-kicker">
            <RatingBadge rating={recipe.rating} />
            <span>{copy.added} {formatDate(recipe.createdAt, locale)}</span>
          </div>
          <h1>{content.title}</h1>
          {content.summary ? <p className="recipe-summary">{content.summary}</p> : null}
          <dl className="recipe-facts">
            {recipe.servings ? <div><dt>{copy.serves}</dt><dd>{recipe.servings}</dd></div> : null}
            {recipe.prepTimeMinutes ? <div><dt>{copy.prep}</dt><dd>{formatMinutes(recipe.prepTimeMinutes, locale)}</dd></div> : null}
            {recipe.cookTimeMinutes ? <div><dt>{copy.cook}</dt><dd>{formatMinutes(recipe.cookTimeMinutes, locale)}</dd></div> : null}
          </dl>
          {content.tags?.length ? (
            <ul className="tag-list" aria-label={copy.tags}>
              {content.tags.map((tag) => <li key={tag}>{tag}</li>)}
            </ul>
          ) : null}
        </div>
        <div className="hero-image">
          {recipe.image ? (
            <img src={`/media/${recipe.id}/${recipe.image.filename}`} alt={content.imageAlt || recipe.image.alt || content.title} />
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
              const prefix = [ingredient.amount, ingredient.unit].filter(Boolean).join(" ");
              return (
                <li key={`${ingredient.name}-${index}`}>
                  {prefix ? <strong>{prefix}</strong> : <span />}
                  <span>{ingredient.name}{ingredient.notes ? <small> {ingredient.notes}</small> : null}</span>
                </li>
              );
            })}
          </ul>
        </section>

        <section className="method" aria-labelledby="method-title">
          <h2 id="method-title">{copy.method}</h2>
          <ol>{content.steps.map((step, index) => <li key={index}><p>{step}</p></li>)}</ol>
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

function ErrorState({ status }: { status: number }) {
  const locale = useLocale();
  const copy = messages[locale];
  return (
    <section className="error-state">
      <p className="eyebrow">{status === 404 ? copy.notFound : copy.error}</p>
      <h1>{status === 404 ? copy.notFoundTitle : copy.serviceErrorTitle}</h1>
      <p role="alert">{status === 404 ? copy.notFoundBody : copy.loadError}</p>
      <Link className="text-link" to={`/${locale}`}>{copy.returnToShelf}</Link>
    </section>
  );
}
