import { Link, useLocation } from "react-router-dom";

import { formatMinutes } from "../format";
import { localizedContent, messages, useLocale } from "../i18n";
import type { RecipeSummary } from "../types";
import { shelfState } from "../navigationState";
import { RatingBadge } from "./RatingBadge";
import { RecipePlaceholder } from "./RecipePlaceholder";

export function RecipeCard({ recipe }: { recipe: RecipeSummary }) {
  const locale = useLocale();
  const location = useLocation();
  const copy = messages[locale];
  const content = localizedContent(recipe, locale);
  return (
    <article className="recipe-card">
      <Link className="card-image" to={`/${locale}/recipes/${recipe.id}`} state={shelfState(location)} aria-label={`${copy.openRecipe} ${content.title}`}>
        {recipe.image ? (
          <img
            src={`/media/${recipe.id}/${recipe.image.thumbnailFilename ?? recipe.image.filename}`}
            alt={content.imageAlt || recipe.image.alt || content.title}
            loading="lazy"
          />
        ) : (
          <RecipePlaceholder title={content.title} locale={locale} className="card-placeholder" />
        )}
        <RatingBadge rating={recipe.rating} hasRating={recipe.hasRating} />
      </Link>
      <div className="card-body">
        <div className="card-meta">
          {recipe.prepTimeMinutes ? <span>{formatMinutes(recipe.prepTimeMinutes, locale)} {copy.prep}</span> : null}
          {recipe.cookTimeMinutes ? <span>{formatMinutes(recipe.cookTimeMinutes, locale)} {copy.cook}</span> : null}
          {recipe.servings ? <span>{copy.serves} {recipe.servings}</span> : null}
          {recipe.timesCooked ? <span>{copy.timesCooked(recipe.timesCooked)}</span> : null}
        </div>
        <h2><Link to={`/${locale}/recipes/${recipe.id}`} state={shelfState(location)}>{content.title}</Link></h2>
        {content.summary ? <p>{content.summary}</p> : null}
        {content.tags?.length ? (
          <ul className="tag-list" aria-label={copy.tags}>
            {content.tags.map((tag) => <li key={tag}>{tag}</li>)}
          </ul>
        ) : null}
      </div>
    </article>
  );
}
