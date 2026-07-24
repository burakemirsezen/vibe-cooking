import { Link } from "react-router-dom";

import { formatMinutes, recipeInitial } from "../format";
import type { RecipeSummary } from "../types";
import { RatingBadge } from "./RatingBadge";

export function RecipeCard({ recipe }: { recipe: RecipeSummary }) {
  return (
    <article className="recipe-card">
      <Link className="card-image" to={`/recipes/${recipe.id}`} aria-label={`Open ${recipe.title}`}>
        {recipe.image ? (
          <img
            src={`/media/${recipe.id}/${recipe.image.filename}`}
            alt={recipe.image.alt || recipe.title}
            loading="lazy"
          />
        ) : (
          <span className="card-placeholder" aria-hidden="true">{recipeInitial(recipe.title)}</span>
        )}
        <RatingBadge rating={recipe.rating} />
      </Link>
      <div className="card-body">
        <div className="card-meta">
          {recipe.prepTimeMinutes ? <span>{formatMinutes(recipe.prepTimeMinutes)} prep</span> : null}
          {recipe.cookTimeMinutes ? <span>{formatMinutes(recipe.cookTimeMinutes)} cook</span> : null}
          {recipe.servings ? <span>Serves {recipe.servings}</span> : null}
        </div>
        <h2><Link to={`/recipes/${recipe.id}`}>{recipe.title}</Link></h2>
        {recipe.summary ? <p>{recipe.summary}</p> : null}
        {recipe.tags?.length ? (
          <ul className="tag-list" aria-label="Tags">
            {recipe.tags.map((tag) => <li key={tag}>{tag}</li>)}
          </ul>
        ) : null}
      </div>
    </article>
  );
}
