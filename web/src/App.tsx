import { Route, Routes } from "react-router-dom";

import { Layout } from "./components/Layout";
import { NotFoundPage } from "./pages/NotFoundPage";
import { RecipePage } from "./pages/RecipePage";
import { ShelfPage } from "./pages/ShelfPage";

export function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<ShelfPage />} />
        <Route path="recipes/:id" element={<RecipePage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  );
}
