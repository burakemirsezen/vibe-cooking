import { Link, Outlet } from "react-router-dom";

export function Layout() {
  return (
    <>
      <header className="site-header">
        <Link className="brand" to="/" aria-label="Vibe Cooking home">
          <span className="brand-mark" aria-hidden="true">VC</span>
          <span>
            <strong>Vibe Cooking</strong>
            <small>Recipes worth repeating</small>
          </span>
        </Link>
        <p className="header-note">Made in conversation. Kept for dinner.</p>
      </header>
      <main>
        <Outlet />
      </main>
      <footer className="site-footer">
        <span>Vibe Cooking</span>
        <span>Your recipes, stored on your terms.</span>
      </footer>
    </>
  );
}
