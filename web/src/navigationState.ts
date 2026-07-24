import type { Location, To } from "react-router-dom";

import type { Locale } from "./types";

interface ShelfNavigationState {
  shelf: {
    pathname: string;
    search?: string;
    hash?: string;
  };
}

export function shelfState(location: Pick<Location, "pathname" | "search" | "hash">): ShelfNavigationState {
  return { shelf: { pathname: location.pathname, search: location.search, hash: location.hash } };
}

export function shelfDestination(state: unknown, locale: Locale): To {
  const shelf = readShelf(state);
  if (!shelf) return `/${locale}`;
  return {
    pathname: localizePath(shelf.pathname, locale),
    search: shelf.search,
    hash: shelf.hash
  };
}

export function localizeShelfState(state: unknown, locale: Locale): ShelfNavigationState | undefined {
  const shelf = readShelf(state);
  if (!shelf) return undefined;
  return { shelf: { ...shelf, pathname: localizePath(shelf.pathname, locale) } };
}

function readShelf(state: unknown): ShelfNavigationState["shelf"] | null {
  if (!state || typeof state !== "object" || !("shelf" in state)) return null;
  const shelf = state.shelf;
  if (!shelf || typeof shelf !== "object" || !("pathname" in shelf) || typeof shelf.pathname !== "string") return null;
  if (!/^\/(en|tr)(?:\/[^/]*)*$/.test(shelf.pathname) || shelf.pathname.includes("/recipes/")) return null;
  const search = "search" in shelf && typeof shelf.search === "string" && /^\?[^#]*$/.test(shelf.search) ? shelf.search : "";
  const hash = "hash" in shelf && typeof shelf.hash === "string" && /^#[^#]*$/.test(shelf.hash) ? shelf.hash : "";
  return { pathname: shelf.pathname, search, hash };
}

function localizePath(pathname: string, locale: Locale): string {
  return pathname.replace(/^\/(en|tr)(?=\/|$)/, `/${locale}`);
}
