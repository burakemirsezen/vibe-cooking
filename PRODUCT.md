# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Vibe Cooking is primarily for a personal household. The owner collaborates with ChatGPT to create and maintain recipes, then uses the public shelf to recover recipes worth cooking again. Friends and family may receive shareable recipe links, but unknown public visitors are not the primary audience.

## Product Purpose

Vibe Cooking turns recipes developed in ChatGPT into a durable household cooking memory. It succeeds when the owner can quickly find a proven recipe, recall prior cooking experience, adjust servings, and cook it again with confidence.

## Positioning

The product joins conversational recipe development with a deliberately small, owner-controlled recipe shelf. ChatGPT is the writing and maintenance interface; the browser is a focused, read-only reference; bilingual recipe records and portable files keep the collection useful outside any single conversation.

## Operating Context

- Recipes are created and refined conversationally in a custom GPT, remaining drafts until the owner explicitly saves them.
- The GPT also records verdicts and dated cooking notes after a recipe has been cooked.
- The responsive browser shelf is used to search, filter, sort, browse, scale, and read saved recipes.
- Language-specific URLs make complete English and Turkish recipes directly shareable.
- The application is self-hosted as one Go process with an embedded React frontend and a file-backed recipe store.

## Capabilities and Constraints

- GPT Actions are the only write interface. They require bearer authentication; the browser and public recipe API are intentionally read-only and have no user authentication.
- Every new recipe stores complete English and Turkish content with equivalent quantities, timings, servings, and meaning.
- Recipes may include estimated calories, protein, carbohydrates, fat, and fiber per serving. These estimates are not medical guidance.
- A recipe may store one generated or user-uploaded image, a liked, neutral, or disliked verdict, and an append-only history of dated cooking notes.
- The shelf supports localized search, rating filters, sorting, pagination, recipe detail pages, and serving scaling.
- Recipes are portable JSON records with adjacent image files. Existing legacy records remain readable without bulk migration.
- The file store is designed for a single running replica unless cross-process storage coordination is added.
- English and Turkish are the confirmed product languages. Additional languages are undecided.

## Brand Commitments

- The product name is **Vibe Cooking**.
- The header and footer retain the Vibe Cooking identity without descriptive slogans.
- Recipe wording and units preserve the owner's choices.
- The product treats ChatGPT as a recipe collaborator, not an autonomous publisher: saving, updating, and deletion require explicit owner intent.

## Evidence on Hand

- Product behavior and architecture: `README.md`
- Current bilingual public-shelf contract and success criteria: `docs/spec-v0.3.md`
- Recipe collaboration, image, mutation, and safety rules: `docs/gpt-instructions.md`
- Public API contract: `docs/openapi.yaml`
- Existing English and Turkish interface copy: `web/src/i18n.ts`
- Existing recipe imagery is stored with user data at runtime; the repository contains no approved marketing photography, testimonials, customer claims, press, or benchmark evidence. Future work must not fabricate them.

## Product Principles

1. Optimize for cooking a trusted recipe again, not for accumulating content.
2. Keep authorship conversational and intentional; no mutation happens without explicit owner direction.
3. Preserve the whole cooking memory: recipe, verdict, adjustments, notes, and provenance.
4. Give English and Turkish experiences equal functional completeness.
5. Keep the collection portable, self-hosted, and operationally small.
