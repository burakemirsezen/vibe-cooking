# Vibe Cooking v0.3 Specification

## Objective

Make the recipe shelf publicly shareable and read-only, support complete English and Turkish experiences, and store estimated nutrition per serving. ChatGPT Actions remain the only write interface.

## Contract

- New and updated recipes contain complete `en` and `tr` content variants.
- Shared fields remain outside translations: servings, times, image, nutrition, rating, notes, and timestamps.
- Nutrition contains estimated calories, protein, carbohydrates, fat, and fiber per serving.
- Existing recipes without translations or nutrition remain readable through their current top-level content.
- Stored top-level content mirrors English for compatibility with existing data and clients.
- Public browser routes are GET/HEAD only. GPT Action mutations retain bearer authentication.
- Ratings and cooking notes remain visible on the public site.

## Website

- Canonical routes are `/en`, `/tr`, `/en/recipes/:id`, and `/tr/recipes/:id`.
- `/` redirects to the browser language when Turkish is preferred, otherwise English.
- A visible `EN / TR` switch preserves the current page and query string.
- All navigation, metadata, labels, errors, empty states, dates, and durations use the selected language.
- Search and pagination operate on the selected translation.
- Header and footer retain the Vibe Cooking identity without descriptive slogans.

## Validation And Migration

- Both translations are required for new Action creates and updates.
- Each translation uses the existing title, summary, ingredient, step, and tag limits.
- Nutrition values must be finite and nonnegative.
- Existing JSON is not rewritten in bulk. Missing translations fall back to legacy content.
- Bilingual content and nutrition are mirrored in `recipe-v0.3.json` so older writers cannot silently erase them from `recipe.json`.
- Updates preserve identity, rating, notes, and image unless image replacement/removal is requested.

## Commands

- Backend: `go vet ./... && go test -race ./...`
- Frontend: `npm --prefix web run lint && npm --prefix web test -- --run && npm --prefix web run build`
- OpenAPI: `npx --yes @redocly/cli lint docs/openapi.yaml`
- Audit: `npm --prefix web audit --audit-level=high`

## Success Criteria

- Existing recipes load after upgrade without manual file edits.
- New recipes return and persist both languages and nutrition.
- Public browser requests cannot mutate recipes, ratings, or notes.
- Language switching preserves recipe identity and produces shareable URLs.
- English and Turkish UI tests, migration tests, Action tests, and production builds pass.

## Boundaries

- Do not add an external translation or nutrition provider.
- Do not expose the Action token to the browser.
- Do not release or deploy without explicit approval.
