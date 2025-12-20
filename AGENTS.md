# Agent Guidelines for enterprise-action

## Build Commands
- **Install dependencies**: `pnpm install` (project uses pnpm as indicated in CONTRIBUTING.md)
- **Development server**: `pnpm run dev`
- **Run tests**: `pnpm test`
- **Single test**: `pnpm test -- [test-file-pattern]`
- **Linting**: `pnpm run lint` (ESlint + Prettier mentioned in CONTRIBUTING.md)
- **Type checking**: `pnpm run typecheck` (if available)

## Code Style Guidelines
- **Language**: TypeScript/React (Storybook configured for React-Vite)
- **Package manager**: pnpm (explicitly mentioned in CONTRIBUTING.md)
- **Linting**: ESLint + Prettier (mentioned in CONTRIBUTING.md)
- **File structure**: 
  - Frontend code in `app/`, `components/`, `pages/`, `src/`
  - Backend code in `server/`, `api/`, `services/`
  - Tests in `tests/` or `__tests__/`
- **Naming conventions**: 
  - Branches: `fix/bug-title`, `feature/new-feature-name`, `docs/update-docs-section`
  - Files: Follow existing patterns in the codebase
- **Import style**: Organize imports with external libraries first, then internal modules
- **Error handling**: Follow TypeScript best practices with proper error boundaries
- **Testing**: Write tests for new features, use appropriate test files (*.test.*, *.spec.*)

## Git Workflow
- Use feature branches with proper naming convention
- Link PRs to issues with `Closes #123` format
- Follow provided PR templates in `.github/`

## Development Environment
- Containerized development available via `.devcontainer/`
- Storybook configured for component development
- Husky pre-commit hooks enabled