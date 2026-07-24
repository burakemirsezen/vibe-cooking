import { Link } from "react-router-dom";

import { formatMinutes, recipeInitial } from "../format";
import { localizedContent, messages, useLocale } from "../i18n";
import type { RecipeSummary } from "../types";
import { RatingBadge } from "./RatingBadge";

export function RecipeCard({ recipe }: { recipe: RecipeSummary }) {
  const locale = useLocale();
  const copy = messages[locale];
  const content = localizedContent(recipe, locale);
  return (
    <article className="recipe-card">
      <Link className="card-image" to={`/${locale}/recipes/${recipe.id}`} aria-label={`${copy.openRecipe} ${content.title}`}>
        {recipe.image ? (
          <img
            src={`/media/${recipe.id}/${recipe.image.filename}`}
            alt={content.imageAlt || recipe.image.alt || content.title}
            loading="lazy"
          />
        ) : (
          <span className="card-placeholder" aria-hidden="true">{recipeInitial(content.title, locale)}</span>
        )}
        <RatingBadge rating={recipe.rating} />
      </Link>
      <div className="card-body">
        <div className="card-meta">
          {recipe.prepTimeMinutes ? <span>{formatMinutes(recipe.prepTimeMinutes, locale)} {copy.prep}</span> : null}
          {recipe.cookTimeMinutes ? <span>{formatMinutes(recipe.cookTimeMinutes, locale)} {copy.cook}</span> : null}
          {recipe.servings ? <span>{copy.serves} {recipe.servings}</span> : null}
        </div>
        <h2><Link to={`/${locale}/recipes/${recipe.id}`}>{content.title}</Link></h2>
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
