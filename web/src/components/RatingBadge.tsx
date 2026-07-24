import type { Rating } from "../types";
import { messages, useLocale } from "../i18n";

export function RatingBadge({ rating }: { rating: Rating }) {
  const locale = useLocale();
  return (
    <span className={`rating rating-${rating}`}>
      <span className="rating-dot" aria-hidden="true" />
      {messages[locale][rating]}
    </span>
  );
}
