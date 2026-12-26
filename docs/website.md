# Official website

`website/` is a static React Router site, independent of the Go module. Read this before changing its content, build or hosting.

## Content

`website/app/content.ts` holds the text and links for every language. Change all languages together, and claim only what the [README](../README.md) supports.

Each language has its own route, so every page is prerendered and can be linked directly. The site hosts no packages; downloads go to GitHub Releases.

The theme script in the page head runs before the first paint to avoid a flash. It repeats the logic in `website/app/lib/theme.ts`, so change both together.

## Development

Use [Bun](https://bun.sh) from `website/`:

```sh
bun install
bun run dev
bun run typecheck
bun run build      # static output in build/client
```

## Base path

The build serves from the domain root. Set `SITE_BASE` when a host serves it from a subpath:

```sh
SITE_BASE=/locus/ bun run build
```

React Router then writes the pages into a folder named after the subpath, while hosts such as GitHub Pages expect them at the root. `website/scripts/postbuild.ts` moves them there and creates `404.html`.

Links to files outside the router must add `import.meta.env.BASE_URL` themselves.

## Hosting

| Host | How it deploys | Base path |
| --- | --- | --- |
| GitHub Pages | [deploy-pages.yml](../.github/workflows/deploy-pages.yml), on pushes to `main` that change `website/` or by hand | `/<repository>/`, or the repository variable `SITE_BASE` |
| Cloudflare | `bun run deploy` from `website/`, by hand | Domain root |

GitHub Pages must use "GitHub Actions" as its source. Cloudflare needs `bunx wrangler login` or `CLOUDFLARE_API_TOKEN`; `bun run preview` serves the same build locally.

App releases are [published separately](build.md#release-notes).
