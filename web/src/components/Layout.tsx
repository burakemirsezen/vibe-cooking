import { Link, Outlet, useLocation } from "react-router-dom";

import { messages, useLocale } from "../i18n";
import { localizeShelfState } from "../navigationState";

export function Layout() {
  const locale = useLocale();
  const copy = messages[locale];
  const location = useLocation();

  function languagePath(nextLocale: "en" | "tr") {
    return `${location.pathname.replace(/^\/(en|tr)(?=\/|$)/, `/${nextLocale}`)}${location.search}${location.hash}`;
  }

  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">{copy.skipToContent}</a>
      <header className="site-header">
        <Link className="brand" to={`/${locale}`} aria-label={copy.home}>
          <span className="brand-mark" aria-hidden="true">VC</span>
          <strong>Vibe Cooking</strong>
        </Link>
        <nav className="language-switch" aria-label={copy.languages}>
          <Link to={languagePath("en")} state={localizeShelfState(location.state, "en")} lang="en" aria-current={locale === "en" ? "page" : undefined}>EN</Link>
          <span aria-hidden="true">/</span>
          <Link to={languagePath("tr")} state={localizeShelfState(location.state, "tr")} lang="tr" aria-current={locale === "tr" ? "page" : undefined}>TR</Link>
        </nav>
      </header>
      <main id="main-content" tabIndex={-1}>
        <Outlet />
      </main>
      <footer className="site-footer">
        <span>Vibe Cooking</span>
      </footer>
    </div>
  );
}
