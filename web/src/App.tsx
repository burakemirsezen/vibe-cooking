import { useEffect } from "react";
import { Navigate, Outlet, Route, Routes, useLocation, useParams } from "react-router-dom";

import { Layout } from "./components/Layout";
import { NotFoundPage } from "./pages/NotFoundPage";
import { RecipePage } from "./pages/RecipePage";
import { ShelfPage } from "./pages/ShelfPage";
import { isLocale, messages } from "./i18n";

export function App() {
  return (
    <Routes>
      <Route index element={<LocaleRedirect />} />
      <Route path="recipes/:id" element={<LegacyRecipeRedirect />} />
      <Route path=":locale" element={<LocaleBoundary />}>
        <Route element={<Layout />}>
          <Route index element={<ShelfPage />} />
          <Route path="recipes/:id" element={<RecipePage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/en" replace />} />
    </Routes>
  );
}

function LegacyRecipeRedirect() {
  const { id = "" } = useParams();
  const location = useLocation();
  return <Navigate to={`/en/recipes/${encodeURIComponent(id)}${location.search}${location.hash}`} replace />;
}

function LocaleRedirect() {
  const location = useLocation();
  const preferred = navigator.languages.find((language) => /^(en|tr)(-|$)/i.test(language));
  const locale = preferred?.toLowerCase().startsWith("tr") ? "tr" : "en";
  return <Navigate to={`/${locale}${location.search}${location.hash}`} replace />;
}

function LocaleBoundary() {
  const { locale } = useParams();
  const validLocale = isLocale(locale);

  useEffect(() => {
    if (validLocale) {
      document.documentElement.lang = locale;
      document.querySelector('meta[name="description"]')?.setAttribute("content", messages[locale].description);
    }
  }, [locale, validLocale]);

  return validLocale ? <Outlet /> : <Navigate to="/en" replace />;
}
