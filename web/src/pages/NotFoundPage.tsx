import { useEffect } from "react";
import { Link, useLocation } from "react-router-dom";

import { messages, useLocale } from "../i18n";
import { shelfDestination } from "../navigationState";

export function NotFoundPage() {
  const locale = useLocale();
  const copy = messages[locale];
  const location = useLocation();

  useEffect(() => {
    document.title = `${copy.notFound} | Vibe Cooking`;
    document.querySelector('meta[name="description"]')?.setAttribute("content", copy.notFoundBody);
  }, [copy.notFound, copy.notFoundBody]);

  return (
    <section className="error-state">
      <p className="eyebrow">404</p>
      <h1>{copy.notFoundTitle}</h1>
      <p>{copy.notFoundBody}</p>
      <Link className="text-link" to={shelfDestination(location.state, locale)}>{copy.returnToShelf}</Link>
    </section>
  );
}
