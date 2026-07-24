# Vibe Cooking

I used ChatGPT for recipes and wanted an easy way to save the ones worth making again. Vibe Cooking connects a custom GPT to a small recipe shelf where I can search, rate, and annotate them later.

## What it does

- Saves finalized recipes through authenticated GPT Actions
- Stores each recipe as portable JSON on disk or NFS
- Saves one ChatGPT-generated or user-uploaded image beside the recipe
- Searches and filters locally in a responsive React interface
- Records liked, neutral, or disliked verdicts and dated cooking notes
- Exports any recipe as Markdown
- Runs as one Go process with an embedded production frontend

## Architecture

```text
ChatGPT -> public Action API -> Go server -> NFS
Browser -> Cloudflare Access -> React app -> Go API -> NFS
```

The React application is compiled by Vite and embedded into the Go binary. Node is needed for builds and local frontend development, but no Node process runs in production.

```text
cmd/vibe-cooking/  executable and environment configuration
internal/app/      HTTP API, file store, images, and tests
web/               React application and embedded production bundle
docs/              GPT Action schema and instructions
```

Recipes use this layout:

```text
/data/
  <recipe-uuid>/
    recipe.json
    image.webp
```

The file store uses temporary files and same-filesystem renames. Deploy one replica with a `Recreate` strategy when the data directory is an NFS mount.

## Quick start

```sh
mise install
npm install
mise run dev
```

Open <http://localhost:8080>. The development task builds the frontend and starts the complete app with local-only defaults.

For React hot reload, run `go run ./cmd/vibe-cooking` and `npm run dev` in separate terminals with the environment variables below.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `LISTEN_ADDRESS` | `:8080` | Go HTTP listen address |
| `DATA_DIR` | `./data` | Recipe and image directory; mount NFS here in production |
| `ACTION_API_TOKEN` | unset | Bearer token for `/api/actions/*`; at least 32 characters |
| `PUBLIC_BASE_URL` | unset | Browser origin returned to ChatGPT, such as `https://recipes.bsezen.com` |

The browser API intentionally has no application-level login. Protect the browser hostname with Cloudflare Access and expose only `/api/actions/*` on the separate Action API hostname. Do not publish the complete service on the Action API hostname.

Suggested production split:

```text
recipes.bsezen.com      Cloudflare Access protects all routes
recipes-api.bsezen.com  Public only for /api/actions/*; bearer token required
```

## ChatGPT setup

Creating custom GPTs and Actions requires a paid ChatGPT plan; ChatGPT Plus is sufficient according to OpenAI's current GPT documentation.

1. Deploy the app behind HTTPS and set a dedicated `ACTION_API_TOKEN`.
2. Create a custom GPT, enable image generation, and paste [`docs/gpt-instructions.md`](docs/gpt-instructions.md) into its instructions.
3. Add [`docs/openapi.yaml`](docs/openapi.yaml) as an Action and configure its authentication as API key, Bearer, using the same token.

OpenAI sends attached conversation files as temporary URLs valid for five minutes. Vibe Cooking accepts only HTTPS URLs under `oaiusercontent.com`, validates JPEG, PNG, or WebP signatures, caps images at 8 MB, and stores the file immediately.

## Build and test

```sh
mise run test
npm run lint
mise run build
```

Build the container with:

```sh
docker build -t vibe-cooking:local .
```

## References

- [Configuring GPT Actions](https://help.openai.com/en/articles/9442513)
- [GPT Action production limits](https://developers.openai.com/api/docs/actions/production)
- [Sending files with GPT Actions](https://developers.openai.com/api/docs/actions/sending-files)
- [Creating and editing GPTs](https://help.openai.com/en/articles/8554397-creating-and-editing-gpts)
