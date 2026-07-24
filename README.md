# Vibe Cooking

I used ChatGPT for recipes and wanted an easy way to save the ones worth making again. Vibe Cooking connects a custom GPT to a small recipe shelf where I can search, rate, and annotate them later.

## What it does

- Saves finalized recipes through authenticated GPT Actions
- Stores complete English and Turkish versions of every new recipe
- Shows estimated calories, protein, carbohydrates, fat, and fiber per serving
- Stores each recipe as portable JSON files
- Saves one ChatGPT-generated or user-uploaded image beside the recipe
- Searches and filters locally in a responsive React interface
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
```

`recipe.json` keeps the English-compatible recipe record. `recipe-v0.3.json` mirrors bilingual content and nutrition so an older binary can update ratings or notes without erasing newer fields.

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
| `ACTION_API_TOKEN` | unset | Bearer token for `/api/actions/*`; at least 32 characters |
| `PUBLIC_BASE_URL` | unset | Browser origin returned to ChatGPT, such as `https://recipes.example.com` |

There is no built-in user or browser authentication. The browser surface is intentionally public and read-only; every mutation is restricted to the bearer-protected GPT Action endpoints under `/api/actions/*`.

## ChatGPT setup

Creating custom GPTs and Actions requires a paid ChatGPT plan; ChatGPT Plus is sufficient according to OpenAI's current GPT documentation.

1. Deploy the app behind HTTPS and set a dedicated `ACTION_API_TOKEN`.
2. Create a custom GPT, enable image generation, and paste [`docs/gpt-instructions.md`](docs/gpt-instructions.md) into its instructions.
3. Replace the example server URL in [`docs/openapi.yaml`](docs/openapi.yaml), add it as an Action, and configure authentication as API key, Bearer, using the same token.
4. Set the Action privacy policy URL to the public URL for [`PRIVACY.md`](PRIVACY.md) in your repository.

OpenAI sends attached conversation files as temporary URLs valid for five minutes. Vibe Cooking accepts only HTTPS URLs under `oaiusercontent.com`, validates JPEG, PNG, or WebP signatures, caps images at 8 MB, and stores the file immediately.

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
