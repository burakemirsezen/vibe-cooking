import { recipeInitial } from "../format";
import type { Locale } from "../types";

export function RecipePlaceholder({ title, locale, className }: { title: string; locale: Locale; className: string }) {
  return (
    <span className={`recipe-placeholder ${className}`} aria-hidden="true">
      <span className="placeholder-meta"><span>VC</span><span>{locale.toUpperCase()}</span></span>
      <span className="placeholder-initial">{recipeInitial(title, locale)}</span>
      <span className="placeholder-folio">V / C</span>
    </span>
  );
}
