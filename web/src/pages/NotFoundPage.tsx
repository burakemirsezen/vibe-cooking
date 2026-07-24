import { Link } from "react-router-dom";

export function NotFoundPage() {
  return (
    <section className="error-state">
      <p className="eyebrow">404</p>
      <h1>Something is off the menu.</h1>
      <p>That page is not on the recipe shelf.</p>
      <Link className="text-link" to="/">Return to the recipe shelf</Link>
    </section>
  );
}
