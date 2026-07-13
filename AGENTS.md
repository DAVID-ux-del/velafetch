# Repository Guidelines

VelaFetch is a pnpm/Turborepo monorepo. Desktop and web applications live in `apps/`; reusable TypeScript packages live in `packages/`; the Go download service is in `apps/core`.

Use Node.js 20+, pnpm 10+, and Go 1.25+. Run `pnpm install` once, `pnpm dev:electron` for desktop development, `pnpm check` for lint/format/type checks, and `pnpm build:electron` for a production build.

Keep changes focused. TypeScript uses ES modules, two-space indentation, PascalCase components, camelCase helpers, and SCREAMING_SNAKE_CASE constants. Preserve the upstream notices in `LICENSE` and document any new configuration.

Do not commit downloaded binaries, dependency directories, build output, caches, credentials, or populated environment files. Use Conventional Commits and target the `main` branch.
