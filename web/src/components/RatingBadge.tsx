import type { Rating } from "../types";

const labels: Record<Rating, string> = {
  liked: "Liked",
  neutral: "Not rated",
  disliked: "Disliked"
};

export function RatingBadge({ rating }: { rating: Rating }) {
  return (
    <span className={`rating rating-${rating}`}>
      <span className="rating-dot" aria-hidden="true" />
      {labels[rating]}
    </span>
  );
}
