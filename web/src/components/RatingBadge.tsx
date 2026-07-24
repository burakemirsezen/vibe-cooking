import type { Rating } from "../types";
import { messages, useLocale } from "../i18n";

export function RatingBadge({ rating, hasRating }: { rating: Rating; hasRating?: boolean }) {
  const locale = useLocale();
  const label = hasRating === false ? "unrated" : rating;
  return (
    <span className={`rating rating-${label}`}>
      <span className="rating-dot" aria-hidden="true" />
      {messages[locale][label]}
    </span>
  );
}
