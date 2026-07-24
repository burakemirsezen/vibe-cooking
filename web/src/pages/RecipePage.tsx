import { startTransition, useEffect, useOptimistic, useRef, useState, useTransition } from "react";
import { Link, useParams } from "react-router-dom";

import { getRecipe, saveFeedback } from "../api";
import { RatingBadge } from "../components/RatingBadge";
import { formatDate, formatMinutes, recipeInitial } from "../format";
import type { FeedbackInput, Rating, Recipe } from "../types";

export function RecipePage() {
  const { id = "" } = useParams();
  const currentID = useRef(id);
  currentID.current = id;
  const [recipe, setRecipe] = useState<Recipe | null>(null);
  const [selectedRating, setSelectedRating] = useState<Rating>("neutral");
  const [note, setNote] = useState("");
  const [cookedAt, setCookedAt] = useState("");
  const [loadError, setLoadError] = useState("");
  const [saveError, setSaveError] = useState("");
  const [saved, setSaved] = useState(false);
  const [isPending, beginSave] = useTransition();
  const [optimisticRecipe, updateOptimisticRecipe] = useOptimistic(
    recipe,
    (current, feedback: FeedbackInput) => {
      if (!current) return current;
      const optimisticNote = feedback.note
        ? [{ note: feedback.note, cookedAt: feedback.cookedAt ?? new Date().toISOString() }]
        : [];
      return { ...current, rating: feedback.rating, notes: [...current.notes, ...optimisticNote] };
    }
  );

  useEffect(() => {
    const controller = new AbortController();
	setRecipe(null);
	setLoadError("");
	setSaveError("");
	setSaved(false);
    getRecipe(id, controller.signal)
      .then((result) => {
        setRecipe(result);
        setSelectedRating(result.rating);
        document.title = `${result.title} | Vibe Cooking`;
      })
      .catch((reason: unknown) => {
        if (!controller.signal.aborted) setLoadError(reason instanceof Error ? reason.message : "The recipe could not be loaded.");
      });
    return () => controller.abort();
  }, [id]);

  function submitFeedback(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaveError("");
    setSaved(false);
    const feedback: FeedbackInput = {
      rating: selectedRating,
      ...(note.trim() ? { note: note.trim() } : {}),
      ...(cookedAt ? { cookedAt: new Date(`${cookedAt}T12:00:00Z`).toISOString() } : {})
    };

    beginSave(async () => {
      updateOptimisticRecipe(feedback);
      try {
        const updated = await saveFeedback(id, feedback);
        if (currentID.current !== id) return;
        startTransition(() => setRecipe(updated));
        setNote("");
        setCookedAt("");
        setSaved(true);
      } catch (reason) {
        if (currentID.current !== id) return;
        setSaveError(reason instanceof Error ? reason.message : "Your feedback could not be saved.");
      }
    });
  }

  if (loadError) {
    return <ErrorState message={loadError} />;
  }
  if (!optimisticRecipe) {
    return <div className="recipe-loading" aria-label="Loading recipe" aria-busy="true" />;
  }

  const shown = optimisticRecipe;
  return (
    <article className="recipe-page">
      <Link className="back-link" to="/">Back to the shelf</Link>
      <header className="recipe-hero">
        <div className="recipe-heading">
          <div className="recipe-kicker">
            <RatingBadge rating={shown.rating} />
            <span>Added {formatDate(shown.createdAt)}</span>
          </div>
          <h1>{shown.title}</h1>
          {shown.summary ? <p className="recipe-summary">{shown.summary}</p> : null}
          <dl className="recipe-facts">
            {shown.servings ? <div><dt>Serves</dt><dd>{shown.servings}</dd></div> : null}
            {shown.prepTimeMinutes ? <div><dt>Prep</dt><dd>{formatMinutes(shown.prepTimeMinutes)}</dd></div> : null}
            {shown.cookTimeMinutes ? <div><dt>Cook</dt><dd>{formatMinutes(shown.cookTimeMinutes)}</dd></div> : null}
          </dl>
          {shown.tags?.length ? (
            <ul className="tag-list" aria-label="Tags">
              {shown.tags.map((tag) => <li key={tag}>{tag}</li>)}
            </ul>
          ) : null}
          <a className="export-link" href={`/api/recipes/${shown.id}/export.md`}>Download Markdown</a>
        </div>
        <div className="hero-image">
          {shown.image ? (
            <img src={`/media/${shown.id}/${shown.image.filename}`} alt={shown.image.alt || shown.title} />
          ) : (
            <span className="hero-placeholder" aria-hidden="true">{recipeInitial(shown.title)}</span>
          )}
        </div>
      </header>

      <div className="recipe-content">
        <section className="ingredients" aria-labelledby="ingredients-title">
          <p className="section-number">01</p>
          <h2 id="ingredients-title">Ingredients</h2>
          <ul>
            {shown.ingredients.map((ingredient, index) => {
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
          <p className="section-number">02</p>
          <h2 id="method-title">Method</h2>
          <ol>{shown.steps.map((step, index) => <li key={index}><p>{step}</p></li>)}</ol>
        </section>
      </div>

      <section className="feedback" id="feedback" aria-labelledby="feedback-title">
        <div className="feedback-copy">
          <p className="section-number">03</p>
          <h2 id="feedback-title">After dinner</h2>
          <p>Record the verdict and leave a note for next time.</p>
          {shown.notes.length ? (
            <div className="cooking-notes">
              <h3>Cooking notes</h3>
              {shown.notes.map((cookingNote, index) => (
                <blockquote key={`${cookingNote.cookedAt}-${index}`}>
                  <p>{cookingNote.note}</p>
                  <footer>Cooked {formatDate(cookingNote.cookedAt)}</footer>
                </blockquote>
              ))}
            </div>
          ) : null}
        </div>
        <form className="feedback-form" onSubmit={submitFeedback}>
          <fieldset disabled={isPending}>
            <legend>Your verdict</legend>
            <RatingOption value="liked" label="Liked" selected={selectedRating} onSelect={setSelectedRating} />
            <RatingOption value="neutral" label="Not sure yet" selected={selectedRating} onSelect={setSelectedRating} />
            <RatingOption value="disliked" label="Disliked" selected={selectedRating} onSelect={setSelectedRating} />
          </fieldset>
          <label htmlFor="cooked-at">When did you cook it?</label>
          <input id="cooked-at" type="date" value={cookedAt} onChange={(event) => setCookedAt(event.target.value)} disabled={isPending} />
          <label htmlFor="cooking-note">Note for next time</label>
          <textarea
            id="cooking-note"
            rows={4}
            maxLength={2000}
            value={note}
            onChange={(event) => setNote(event.target.value)}
            placeholder="More lemon, less salt, double the sauce..."
            disabled={isPending}
          />
          <button type="submit" disabled={isPending}>{isPending ? "Saving..." : "Save verdict"}</button>
          {saveError ? <p className="form-message status-error" role="alert">{saveError}</p> : null}
          {saved ? <p className="form-message status-success" role="status">Verdict saved.</p> : null}
        </form>
      </section>
    </article>
  );
}

function RatingOption({ value, label, selected, onSelect }: {
  value: Rating;
  label: string;
  selected: Rating;
  onSelect: (rating: Rating) => void;
}) {
  return (
    <label className="rating-option">
      <input type="radio" name="rating" value={value} checked={selected === value} onChange={() => onSelect(value)} />
      <span>{label}</span>
    </label>
  );
}

function ErrorState({ message }: { message: string }) {
  return (
    <section className="error-state">
      <p className="eyebrow">Not found</p>
      <h1>Something is off the menu.</h1>
      <p role="alert">{message}</p>
      <Link className="text-link" to="/">Return to the recipe shelf</Link>
    </section>
  );
}
