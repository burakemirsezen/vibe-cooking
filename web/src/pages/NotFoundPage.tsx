import { Link } from "react-router-dom";

import { messages, useLocale } from "../i18n";

export function NotFoundPage() {
  const locale = useLocale();
  const copy = messages[locale];
  return (
    <section className="error-state">
      <p className="eyebrow">404</p>
      <h1>{copy.notFoundTitle}</h1>
      <p>{copy.notFoundBody}</p>
      <Link className="text-link" to={`/${locale}`}>{copy.returnToShelf}</Link>
    </section>
  );
}
