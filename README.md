# Vibe Cooking

Vibe Cooking is a private, lightweight recipe shelf designed to work with a custom ChatGPT. Develop a recipe in conversation, ask ChatGPT to save it, then browse, search, rate, and annotate it in the web app.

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

Recipes use this layout:

```text
/data/
  <recipe-uuid>/
    recipe.json
    image.webp
```

The file store uses temporary files and same-filesystem renames. Deploy one replica with a `Recreate` strategy when the data directory is an NFS mount.

## Local development

Install the pinned Go and Node versions with [Mise](https://mise.jdx.dev/):

```sh
mise install
npm install
```

Run the Go API and Vite frontend in separate terminals:

```sh
ACTION_API_TOKEN="$(openssl rand -hex 32)" PUBLIC_BASE_URL="http://localhost:5173" go run .
npm run dev
```

Open <http://localhost:5173>. Vite proxies `/api` and `/media` to Go on port 8080.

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

1. Deploy the app behind HTTPS with TLS 1.2 or later.
2. Generate a dedicated token with `openssl rand -hex 32` and set `ACTION_API_TOKEN`.
3. In the custom GPT editor, enable image generation and create an Action.
4. Paste [`docs/openapi.yaml`](docs/openapi.yaml) into the Action schema editor.
5. Configure Action authentication as API key, Bearer, using the same token.
6. Add [`docs/gpt-instructions.md`](docs/gpt-instructions.md) to the GPT instructions.
7. Test saving, searching, feedback, an uploaded photo, and a generated image in Preview.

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
