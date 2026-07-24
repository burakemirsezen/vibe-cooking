# Vibe Cooking

I used ChatGPT for recipes and wanted an easy way to save the ones worth making again. Vibe Cooking connects a custom GPT to a small recipe shelf where I can search, rate, and annotate them later.

## What it does

- Saves finalized recipes through authenticated GPT Actions
- Stores complete English and Turkish versions of every new recipe
- Shows estimated calories, protein, carbohydrates, fat, and fiber per serving
- Stores each recipe as portable JSON files
- Saves one ChatGPT-generated or user-uploaded image beside the recipe
- Searches, filters, sorts, and paginates through a responsive React interface
- Publishes a read-only recipe shelf with shareable language-specific links
- Records liked, neutral, or disliked verdicts and dated cooking notes through ChatGPT
- Runs as one Go process with an embedded production frontend

## Architecture

```text
ChatGPT -> authenticated Action API -> Go server -> storage
Browser -> public read-only React app -> Go API -> storage
```

The React application is compiled by Vite and embedded into the Go binary. Node is needed for builds and local frontend development, but no Node process runs in production.

```text
cmd/vibe-cooking/  executable and environment configuration
internal/app/      HTTP API, file store, images, and tests
web/               React application and embedded production bundle
docs/              GPT Action schema and instructions
deploy/docker/      production container build
```

Recipes use this layout:

```text
/data/
  <recipe-uuid>/
    recipe.json
    recipe-v0.3.json
    image.webp
    thumbnail.jpg
```

`recipe.json` keeps the English-compatible recipe record. `recipe-v0.3.json` mirrors bilingual content, nutrition, and the explicit-rating marker so legacy neutral records remain distinguishable from explicitly neutral ratings.

The file store uses temporary files and same-filesystem renames. Run one replica unless the storage layer is given cross-process coordination.

## Quick start

```sh
mise install
mise run setup
mise run dev
```

Open <http://localhost:8080>. The development task builds the frontend and starts the complete app with local-only defaults.

For React hot reload, run `go run ./cmd/vibe-cooking` and `npm --prefix web run dev` in separate terminals with the environment variables below.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `LISTEN_ADDRESS` | `:8080` | Go HTTP listen address |
| `DATA_DIR` | `./data` | Persistent recipe and image directory |
| `ACTION_API_TOKEN` | unset | Bearer token for recipe Action routes; at least 32 characters |
| `PUBLIC_BASE_URL` | unset | Canonical public origin for website links and the OpenAPI server, such as `https://recipes.example.com` |

There is no built-in user or browser authentication. The browser surface is intentionally public and read-only; every mutation is restricted to the bearer-protected GPT Action endpoints under `/api/actions/*`.

## Public recipe API

`GET /api/recipes` returns localized recipe summaries using this read-only query contract:

| Parameter | Values | Default |
| --- | --- | --- |
| `locale` | `en`, `tr` | `en` |
| `query` | Up to 200 characters; searches the selected locale's title, summary, ingredients, and tags with Turkish-aware case normalization | empty |
| `rating` | `liked`, `neutral`, `disliked`, `unrated` | all |
| `page` | Positive integer | `1` |
| `pageSize` | `1` to `50` | `12` |
| `sort` | `updated`, `latest-cooked`, `most-cooked` | `updated` |

The response is `{ "recipes": [...], "count": 42, "page": 1, "pageSize": 12, "totalPages": 4 }`. `count` is the total number of matching recipes. `neutral` includes only explicitly neutral recipes, while `unrated` selects recipes without an explicit verdict.

## ChatGPT setup

Creating custom GPTs and Actions requires a paid ChatGPT plan; ChatGPT Plus is sufficient according to OpenAI's current GPT documentation.

1. Deploy the app behind HTTPS, set `PUBLIC_BASE_URL` to its public website origin, and set a dedicated `ACTION_API_TOKEN`. The website and GPT Actions can share this one host; a separate API origin is not required.
2. Create a custom GPT, enable image generation, and paste [`docs/gpt-instructions.md`](docs/gpt-instructions.md) into its instructions.
3. Import the deployed schema URL, `https://<your-public-origin>/api/actions/openapi.yaml`, as an Action. For this deployment, use `https://recipes.bsezen.com/api/actions/openapi.yaml`. The endpoint uses `PUBLIC_BASE_URL` as the OpenAPI server origin.
4. Configure Action authentication as API key, Bearer, using the same `ACTION_API_TOKEN`.
5. Set the Action privacy policy URL to the public URL for [`PRIVACY.md`](PRIVACY.md) in your repository.

OpenAI sends attached conversation files as temporary URLs valid for five minutes. Vibe Cooking accepts only HTTPS URLs under `oaiusercontent.com`, fully decodes JPEG, PNG, or WebP images, caps file size and decoded dimensions, and stores the original plus one JPEG thumbnail immediately.

## Backup

Stop the server before taking a raw backup so files cannot change while the archive is being written, then run:

```sh
vibe-cooking backup /path/to/vibe-cooking-backup.zip
```

The command refuses to overwrite an existing destination and excludes temporary directories and symlinks.

## Build and test

```sh
mise run test
npm --prefix web run lint
mise run build
```

Build the container with:

```sh
docker build -f deploy/docker/Dockerfile -t vibe-cooking:local .
```

## References

- [Configuring GPT Actions](https://help.openai.com/en/articles/9442513)
- [GPT Action production limits](https://developers.openai.com/api/docs/actions/production)
- [Sending files with GPT Actions](https://developers.openai.com/api/docs/actions/sending-files)
- [Creating and editing GPTs](https://help.openai.com/en/articles/8554397-creating-and-editing-gpts)
